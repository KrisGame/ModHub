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
'@
}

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
  } finally {
    [void][ModHubNativeResources]::FreeLibrary($module)
  }
  Write-Output "[OK] Embedded and verified $count icon sizes in $exePath"
} finally {
  if (-not $commitStarted) {
    [void][ModHubNativeResources]::EndUpdateResource($update, $true)
  }
}
