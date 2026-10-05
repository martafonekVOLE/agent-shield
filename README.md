# Agent Sheild 🛡️

Agent Shield is an agent-agnostic security tool designed to enable safer and more secure use of AI agents.

## How does it work?
It monitors the sources agents access and evaluates their trustworthiness by comparing them against an optional Threat Intelligence database.
This provides an additional layer of protection against malicious or compromised websites, helping prevent agents from accessing untrusted resources.

Unlike agentic tools that rely solely on preflight prompts to determine whether a website is malicious, Agent Shield provides an independent security layer that can be applied across different agents and agentic frameworks.
By continuously validating the resources an agent uses against up-to-date Threat Intelligence, Agent Shield helps reduce the risk of agents interacting with potentially harmful websites.

### Can you be a little more specific? YES!
If you are wondering what you can do with Agent Shield, here are some of the key capabilities:

- **Choose your Threat Intelligence source** — decide which TI provider or database Agent Shield should use to evaluate the trustworthiness of the resources your agents access. This allows you to integrate the tool with the threat intelligence that best fits your security requirements.
- **Define your own allow/deny lists** — create a local list of trusted or explicitly blocked domains. This gives you full control over specific resources, allowing you to override TI results when necessary or enforce your own security policies.
- **Protect your agents independently of the framework** — because Agent Shield is agent-agnostic, it can provide an additional security layer without requiring you to modify or rely on a specific agentic framework.
- **Validate sources before agents access them** — Agent Shield evaluates the resources an agent wants to use and can prevent access when a domain is identified as malicious, untrusted, or explicitly blocked by your policies.

## Examples

```bash
usage:
  agent-shield run [--profile X] [--] <command> [args...]
  agent-shield log
  agent-shield install --claude|--codex [--claude --codex ...]
  agent-shield allow <domain>[,<domain>...]
  agent-shield block <domain>[,<domain>...]
  agent-shield unallow <domain>[,<domain>...]
  agent-shield unblock <domain>[,<domain>...]
  agent-shield rebuild
  agent-shield claude-hook
  agent-shield codex-hook
  agent-shield session-start
```
