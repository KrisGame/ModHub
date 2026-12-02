param(
  [Parameter(Mandatory = $true)][string]$Executable,
  [Parameter(Mandatory = $true)][string]$Icon
)

$ErrorActionPreference = 'Stop'
$exePath = (Resolve-Path -LiteralPath $Executable).Path
$iconPath = (Resolve-Path -LiteralPath $Icon).Path
$ico = [System.IO.File]::ReadAllBytes($iconPath)

if ($ico.Length -lt 6 -or [BitConverter]::ToUInt16($ico, 0) -ne 0 -or [BitConverter]::ToUInt16($ico, 2) -ne 1) {
  throw "Invalid Windows icon file: $iconPath"
}

$count = [BitConverter]::ToUInt16($ico, 4)
if ($count -lt 1 -or $ico.Length -lt (6 + 16 * $count)) {
  throw "Windows icon has no complete image entries: $iconPath"
}

if (-not ([System.Management.Automation.PSTypeName]'ModHubNativeResources').Type) {
  Add-Type -TypeDefinition @'
using System;
using System.ComponentModel;
using System.Runtime.InteropServices;

public static class ModHubNativeResources {
    [DllImport("kernel32.dll", CharSet = CharSet.Unicode, SetLastError = true)]
    public static extern IntPtr BeginUpdateResource(string fileName, bool deleteExistingResources);

    [DllImport("kernel32.dll", SetLastError = true)]
    public static extern bool UpdateResource(IntPtr update, IntPtr type, IntPtr name, ushort language, byte[] data, uint dataSize);

    [DllImport("kernel32.dll", SetLastError = true)]
    public static extern bool EndUpdateResource(IntPtr update, bool discard);

    public static void SaveResources(IntPtr update, string fileName) {
        if (!EndUpdateResource(update, false)) {
            int error = Marshal.GetLastWin32Error();
            throw new Win32Exception(error, String.Format(
                "Cannot save executable icon resources to '{0}' (Win32 {1}): {2}",
                fileName, error, new Win32Exception(error).Message));
        }
    }

    [DllImport("kernel32.dll", CharSet = CharSet.Unicode, SetLastError = true)]
    public static extern IntPtr LoadLibraryEx(string fileName, IntPtr file, uint flags);

    [DllImport("kernel32.dll", SetLastError = true)]
    public static extern IntPtr FindResource(IntPtr module, IntPtr name, IntPtr type);

    [DllImport("kernel32.dll", SetLastError = true)]
    public static extern bool FreeLibrary(IntPtr module);

    public static string LastError() {
        return new Win32Exception(Marshal.GetLastWin32Error()).Message;
    }
}

public static class ModHubVersionResource {
    static void Pad(System.IO.BinaryWriter w) { while (w.BaseStream.Position % 4 != 0) w.Write((byte)0); }
    static byte[] Block(string key, ushort type, ushort valueLength, byte[] value, params byte[][] children) {
        using (var stream = new System.IO.MemoryStream()) using (var w = new System.IO.BinaryWriter(stream)) {
            w.Write((ushort)0); w.Write(valueLength); w.Write(type);
            w.Write(System.Text.Encoding.Unicode.GetBytes(key + "\0")); Pad(w);
            if (value != null) w.Write(value);
            foreach (var child in children) { Pad(w); w.Write(child); }
            if (stream.Length > ushort.MaxValue) throw new InvalidOperationException("Version resource too large");
            stream.Position = 0; w.Write((ushort)stream.Length); return stream.ToArray();
        }
    }
    public static byte[] Build(string version, string[] keys, string[] values) {
        var v = Version.Parse(version);
        if (v.Major > 65535 || v.Minor > 65535 || v.Build < 0 || v.Build > 65535 || v.Revision < 0 || v.Revision > 65535) throw new ArgumentException("Invalid Windows version");
        var strings = new byte[keys.Length + 1][];
        for (int i = 0; i < keys.Length; i++) {
            var data = System.Text.Encoding.Unicode.GetBytes(values[i] + "\0");
            strings[i] = Block(keys[i], 1, (ushort)(values[i].Length + 1), data);
        }
        strings[keys.Length] = Block("FileVersion", 1, (ushort)(version.Length + 1), System.Text.Encoding.Unicode.GetBytes(version + "\0"));
        var table = Block("040904E4", 1, 0, null, strings);
        var stringInfo = Block("StringFileInfo", 1, 0, null, table);
        var translation = Block("Translation", 0, 4, new byte[] { 0x09, 0x04, 0xE4, 0x04 });
        var varInfo = Block("VarFileInfo", 1, 0, null, translation);
        byte[] fixedInfo;
        using (var s = new System.IO.MemoryStream()) using (var w = new System.IO.BinaryWriter(s)) {
            w.Write(0xFEEF04BDu); w.Write(0x00010000u);
            uint ms = ((uint)v.Major << 16) | (uint)v.Minor, ls = ((uint)v.Build << 16) | (uint)v.Revision;
            w.Write(ms); w.Write(ls); w.Write(ms); w.Write(ls);
            w.Write(0x3Fu); w.Write(0u); w.Write(0x00040004u); w.Write(1u); w.Write(0u); w.Write(0u); w.Write(0u);
            fixedInfo = s.ToArray();
        }
        return Block("VS_VERSION_INFO", 0, (ushort)fixedInfo.Length, fixedInfo, stringInfo, varInfo);
    }
}
'@
}

$windowsDir = Join-Path (Split-Path (Split-Path $PSScriptRoot -Parent) -Parent) 'backend\build\windows'
$info = Get-Content -LiteralPath (Join-Path $windowsDir 'info.json') -Raw | ConvertFrom-Json
$manifestBytes = [System.IO.File]::ReadAllBytes((Join-Path $windowsDir 'wails.exe.manifest'))
$properties = @($info.info.'0000'.PSObject.Properties)
$versionBytes = [ModHubVersionResource]::Build($info.fixed.file_version, [string[]]@($properties.Name), [string[]]@($properties.Value))

$update = [ModHubNativeResources]::BeginUpdateResource($exePath, $false)
if ($update -eq [IntPtr]::Zero) {
  throw "Cannot open executable resources: $([ModHubNativeResources]::LastError())"
}

$commitStarted = $false
try {
  $groupStream = [System.IO.MemoryStream]::new()
  $writer = [System.IO.BinaryWriter]::new($groupStream)
  $writer.Write([UInt16]0)
  $writer.Write([UInt16]1)
  $writer.Write([UInt16]$count)

  for ($index = 0; $index -lt $count; $index++) {
    $entryOffset = 6 + 16 * $index
    $byteCount = [BitConverter]::ToUInt32($ico, $entryOffset + 8)
    $imageOffset = [BitConverter]::ToUInt32($ico, $entryOffset + 12)
    if ($byteCount -lt 1 -or [uint64]$imageOffset + $byteCount -gt $ico.Length) {
      throw "Windows icon entry $index points outside the icon file."
    }

    $imageBytes = [byte[]]::new([int]$byteCount)
    [Array]::Copy($ico, [int]$imageOffset, $imageBytes, 0, [int]$byteCount)
    $resourceId = $index + 1
    $imageResource = [ModHubNativeResources]::UpdateResource(
      $update, [IntPtr]3, [IntPtr]$resourceId, [UInt16]0x0409, $imageBytes, [UInt32]$imageBytes.Length
    )
    if (-not $imageResource) {
      throw "Cannot add icon image ${resourceId}: $([ModHubNativeResources]::LastError())"
    }

    $writer.Write($ico[$entryOffset])
    $writer.Write($ico[$entryOffset + 1])
    $writer.Write($ico[$entryOffset + 2])
    $writer.Write($ico[$entryOffset + 3])
    $writer.Write([BitConverter]::ToUInt16($ico, $entryOffset + 4))
    $writer.Write([BitConverter]::ToUInt16($ico, $entryOffset + 6))
    $writer.Write($byteCount)
    $writer.Write([UInt16]$resourceId)
  }

  $writer.Flush()
  $groupBytes = $groupStream.ToArray()
  $writer.Dispose()
  $groupStream.Dispose()

  $groupResource = [ModHubNativeResources]::UpdateResource(
    $update, [IntPtr]14, [IntPtr]1, [UInt16]0x0409, $groupBytes, [UInt32]$groupBytes.Length
  )
  if (-not $groupResource) {
    throw "Cannot add application icon group: $([ModHubNativeResources]::LastError())"
  }

  if (-not [ModHubNativeResources]::UpdateResource($update, [IntPtr]24, [IntPtr]1, [UInt16]0x0409, $manifestBytes, [UInt32]$manifestBytes.Length)) {
    throw "Cannot add application manifest: $([ModHubNativeResources]::LastError())"
  }
  if (-not [ModHubNativeResources]::UpdateResource($update, [IntPtr]16, [IntPtr]1, [UInt16]0x0409, $versionBytes, [UInt32]$versionBytes.Length)) {
    throw "Cannot add application version: $([ModHubNativeResources]::LastError())"
  }

  $commitStarted = $true
  [ModHubNativeResources]::SaveResources($update, $exePath)
  $module = [ModHubNativeResources]::LoadLibraryEx($exePath, [IntPtr]::Zero, [UInt32]2)
  if ($module -eq [IntPtr]::Zero) {
    throw "Cannot verify executable icon resources: $([ModHubNativeResources]::LastError())"
  }
  try {
    $embeddedGroup = [ModHubNativeResources]::FindResource($module, [IntPtr]1, [IntPtr]14)
    if ($embeddedGroup -eq [IntPtr]::Zero) {
      throw "Executable icon resource group is missing after update."
    }
    if ([ModHubNativeResources]::FindResource($module, [IntPtr]1, [IntPtr]24) -eq [IntPtr]::Zero -or [ModHubNativeResources]::FindResource($module, [IntPtr]1, [IntPtr]16) -eq [IntPtr]::Zero) {
      throw 'Executable manifest or version resource is missing after update.'
    }
  } finally {
    [void][ModHubNativeResources]::FreeLibrary($module)
  }
  $actualVersion = [System.Diagnostics.FileVersionInfo]::GetVersionInfo($exePath)
  if ($actualVersion.FileVersion -ne $info.fixed.file_version -or $actualVersion.ProductVersion -ne $info.info.'0000'.ProductVersion) {
    throw "Executable version metadata mismatch: file=$($actualVersion.FileVersion), product=$($actualVersion.ProductVersion)"
  }
  Write-Output "[OK] Embedded and verified $count icon sizes, manifest and version in $exePath"
} finally {
  if (-not $commitStarted) {
    [void][ModHubNativeResources]::EndUpdateResource($update, $true)
  }
}
