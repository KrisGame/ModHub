---
name: clarify-task
description: Interpret ambiguous or multi-part ModHub requests and prepare a concise, faithful task brief before implementation or delegation. Skip for straightforward requests.
---

# Clarify task

Use this workflow when a request is ambiguous, informal, multi-part, or needs a handoff. Interpret the request together with the conversation, screenshots, and relevant project context.

- Identify the desired result, explicit requirements, constraints, and relevant existing behavior. Preserve all parts of the user's request and their terminology where it matters.
- Distinguish stated requirements from assumptions and avoid inventing features, changing the scope, or granting permissions. Inspect the smallest relevant project context to resolve uncertainty.
- For implementation, form a short working brief covering the outcome, necessary changes, and acceptance criteria. Include concrete paths and constraints when delegating; clearly identify assumptions. Keep the brief internal unless the user asks to see it or an assumption needs to be communicated.
- If an essential decision cannot reasonably be inferred and would change the result, ask a concise question while continuing independent work. Otherwise choose a reasonable assumption and proceed.
- For a request to rewrite a prompt, return the rewritten prompt instead of executing it unless the user also asks for execution. For an action request, carry out the task rather than stopping after the brief.
- Avoid invoking a second model or performing a separate rewriting pass for simple requests. Use the model selected in the current chat; do not spawn subagents unless the user explicitly asks.
