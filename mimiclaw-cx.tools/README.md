# mimiclaw in CX

A port of the agent core of
[memovai/mimiclaw](https://github.com/memovai/mimiclaw) at commit
`dcc1c8c7bcccfc60bc336c76666b67d4bdb50648` to CX. mimiclaw is MIT
licensed; its license is in [mimiclaw-c/LICENSE](../mimiclaw-c/LICENSE) and
covers the upstream files and the port, which is a derivative work.

mimiclaw is the codebase femtoclaw was forked from, so this port starts from
the [femtoclaw port](../femtoclaw-cx.tools/README.md). The wrappers, the tape, the JSON
helpers and the session and memory code are the same. What differs is the
context text, the tool list, the working status, the fixed Anthropic URL and
`get_current_time`.

- [`mimiclaw-c/`](../mimiclaw-c) holds the C reference the host harness compiles: the
  upstream files of that commit, and on top of them the date patch, a new
  `main-date_format.h` and the calls to it, see
  [docs/DateFormat.md](../docs/DateFormat.md). Their upstream folders are part of the file name, with
  a `-` for each `/`, so `main/agent/agent_loop.c` is
  `main-agent-agent_loop.c`.
- [`mimiclaw-cx/`](../mimiclaw-cx) is the CX port, one declaration per
  `nnn-name.cx` file.
- [`mimiclaw-cx.test/`](../mimiclaw-cx.test) holds the tests, as flat files
  named after the test. The `tool-`, `pair-` and `chain-` tests are
  generated from `tests.table`, see the
  [main README](../microagents-cx.tools/README.md).
- `mimiclaw-cx.tools/`, this folder, has the host harness and
  `build-reference.sh`, which rebuilds the upstream tree in `build/` and
  compiles the harness against it.
  The harness is adapted from the femtoclaw one, and the `shim-` headers
  stand in for ESP-IDF and FreeRTOS.

## What is ported

The Anthropic provider path of the agent loop: build the system prompt from
SOUL.md, USER.md, MEMORY.md and the daily notes of the last three days, load
the chat session, call the model with the tool list, run the tools it asks
for, loop until a final answer, save the session and send the reply, with
the skill summary of `skills/` in the system prompt. Five tools are ported:
`get_current_time`, `read_file`, `write_file`, `edit_file` and `list_dir`.
The other seven stay registered, so the tool list sent to the model is the
reference one. `web_search`, the cron tools and the GPIO tools return
`Error: tool '<name>' is not available in the host build` in both the port
and the harness.

`get_current_time` in mimiclaw has no local clock branch. It sends a HEAD
request to `https://api.telegram.org/`, reads its Date header strictly as an
IMF-fixdate and prints the time as `yymmdd hhmmss`. The HEAD request goes
through a `net-head` wrapper. Upstream switched `TZ` to Pacific time here;
the date patch keeps every date in UTC, see
[docs/DateFormat.md](../docs/DateFormat.md).

Left out: Wi-Fi, Telegram, Feishu, WebSocket, GPIO, OTA, the serial CLI, the
OpenAI provider path, the HTTP CONNECT proxy (and its chunked decoder), NVS,
the FreeRTOS task setup, the cron_add input patch (it only changes what
cron_add receives), `settimeofday` (the clock wrapper is the clock), and three of
the fixed C buffers: the 16 KB system prompt, the 8 KB tool output and the
listing buffer of `list_dir`.

The port cuts where C cuts, and reports each cut in `port-report.txt`: the
channel and chat id of `mimi_msg_t`, the id and name of a tool call in
`llm_tool_call_t`, MEMORY.md and the recent notes at the 4 KB of `mem_buf`
and `recent_buf`, a session line at the 2047 bytes `fgets` reads, the
history at its 32 KB buffer (C then sends no history), and the skill
summary at 2 KB.

SPIFFS has no directories, only file names with slashes in them, and
`list_dir` and the skill summary read it with `opendir("/spiffs")`. The
harness shims `opendir` and `readdir` to list every file below `spiffs/` by
its relative path in byte order, and the port's `dir-list` wrapper lists the
same way, both through `backendstore listdir`. A device lists in SPIFFS
order, which is not covered.

The API key is not part of the request body. The harness sets one in
`shim-mimi_secrets.h` because `llm_chat_tools` refuses to run without
it.

## Tape

The records are those of the femtoclaw port, `file-write` and `dir-list`
among them, plus one:

```
net-head	https://api.telegram.org/	ok	Mon, 23 Nov 2026 10:44:24 GMT
```

The fields are the URL, `ok` or `error`, and the Date header. In live and
record mode the port gets them from `backendstore head`. Model requests keep
the URL the agent asked for, `https://api.anthropic.com/v1/messages`, on the
tape; the wrapper and the harness send them to the `++backend` server with the
same path.

## File mapping

| Reference file : function | Port file |
|---|---|
| mimi_config.h, bus/message_bus.h channel names | 000-configuration-values.cx |
| (new) text building without sprintf | 001-join-strings.cx |
| (new) wrappers: mode, state, byte table, tape | 002 to 022 |
| (new) port-report.txt, the reports of what C passes over | 015-port-report-values.cx, 016-port-report.cx |
| (new) file wrapper | 023-file-read.cx, 024-file-append-open.cx, 025-file-append.cx, 026-file-write.cx |
| (new) directory wrapper, the port of opendir and readdir on SPIFFS | 027-dir-list.cx |
| (new) clock wrapper, the port of `time(NULL)` | 028-clock-now.cx |
| (new) network wrapper for POST | 029-url-path.cx to 031-net-post.cx |
| (new) network wrapper for HEAD | 032-live-net-head.cx, 033-net-head.cx |
| bus/message_bus.h : mimi_msg_t | 034-inbound-message.cx |
| bus/message_bus.c : message_bus_pop_inbound (wrapper) | 035-inbound-next.cx |
| bus/message_bus.c : message_bus_pop_inbound, the strncpy into the message | 036-inbound-message-fit.cx |
| cJSON : parse into a tree, print unformatted, GetObjectItem, print_number, the shared JSON layer | 037 to 061 |
| date_format.h : the shared date layer, yymmdd and yymmdd hhmmss on int32 time, date_parse_http | 062 to 068 |
| memory/memory_store.c : get_date_str | 069-memory-date-string.cx |
| memory/memory_store.c : memory_read_long_term | 070-memory-read-long-term.cx |
| memory/memory_store.c : memory_read_recent | 071-memory-read-recent.cx |
| (new) fgets into a fixed buffer | 072-skill-read-line.cx |
| skills/skill_loader.c : extract_title | 073-skill-extract-title.cx |
| skills/skill_loader.c : extract_description | 074-skill-extract-description.cx |
| skills/skill_loader.c : skill_loader_build_summary | 075-skill-build-summary.cx |
| agent/context_builder.c : append_file | 076-context-append-file.cx |
| agent/context_builder.c : context_build_system_prompt | 077-context-build-system-prompt.cx |
| memory/session_mgr.c : session_path | 078-session-path.cx |
| memory/session_mgr.c : session_append | 079-session-append.cx |
| memory/session_mgr.c : session_get_history_json | 080-session-history-messages.cx |
| tools/tool_registry.h : mimi_tool_t | 081-tool-definition.cx |
| tools/tool_registry.c : tool_registry_init | 082-tool-definitions.cx |
| tools/tool_registry.c : build_tools_json | 083-tools-json.cx |
| tools/tool_files.c : validate_path | 084-tool-validate-path.cx |
| tools/tool_files.c : tool_read_file_execute | 085-tool-read-file.cx |
| tools/tool_files.c : tool_write_file_execute | 086-tool-write-file.cx |
| tools/tool_files.c : tool_edit_file_execute | 087-tool-edit-file.cx |
| tools/tool_files.c : tool_list_dir_execute | 088-tool-list-dir.cx |
| tools/tool_get_time.c : tool_get_time_execute, fetch_time_direct | 089-tool-get-time.cx |
| (new) code tool wrapper, run_cx and check through backendstore tool, see microagents-cx.tools/README.md | 090-live-tool-run.cx, 091-tool-run.cx |
| harness.c : tool stubs | 092-tool-unavailable.cx |
| tools/tool_registry.c : tool_registry_execute | 093-tool-registry-execute.cx |
| llm/llm_proxy.h : llm_tool_call_t | 094-tool-call.cx |
| llm/llm_proxy.h : llm_response_t | 095-llm-reply.cx |
| llm/llm_proxy.c : llm_chat_tools, the strncpy into llm_tool_call_t | 096-llm-tool-call-fit.cx |
| llm/llm_proxy.c : llm_chat_tools, request body | 097-llm-request-body.cx |
| llm/llm_proxy.c : llm_chat_tools, response parsing | 098-llm-parse-reply.cx |
| llm/llm_proxy.c : llm_api_url, the fixed Anthropic URL in MimiLlmApiUrl | 000-configuration-values.cx |
| llm/llm_proxy.c : llm_chat_tools | 099-llm-chat-tools.cx |
| agent/agent_loop.c : build_assistant_content | 100-agent-assistant-content.cx |
| agent/agent_loop.c : append_turn_context_prompt | 101-agent-turn-context.cx |
| agent/agent_loop.c : build_tool_results | 102-agent-tool-results.cx |
| harness.c : message_bus_push_outbound | 103-message-bus-push-outbound.cx |
| agent/agent_loop.c : agent_loop_task, one message | 104-agent-process-message.cx |
| agent/agent_loop.c : agent_loop_task, the loop | 105-agent-loop-run.cx |
| main/mimi.c : app_main, reduced to start and stop | 106-main.cx |

## Running the port

```
cx mimiclaw-cx ++mode=replay ++tape=tape.txt
cx mimiclaw-cx ++mode=record ++tape=tape.txt ++inbound=inbound.txt ++client=backendstore ++backend=http://127.0.0.1:18080
```

Run it in the directory that holds `spiffs/`. `inbound.txt` has the format of
the femtoclaw port. Recording needs network access for the HEAD request;
when it fails the tape records `error` and the tool reports
`Error: failed to fetch time (ESP_FAIL)`, as the reference does.
