# femtoclaw in CX

A port of the agent core of
[manjunathshiva/femtoclaw](https://github.com/manjunathshiva/femtoclaw) at
commit `389effb450e4db2d2806af5c78010f4b38c114ad` to CX. femtoclaw is MIT
licensed; its license is in [femtoclaw-c/LICENSE](../femtoclaw-c/LICENSE)
and covers the upstream files and the port, which is a derivative work.
femtoclaw is forked from [memovai/mimiclaw](https://github.com/memovai/mimiclaw),
also MIT, whose notice is kept in
[femtoclaw-c/LICENSE-mimiclaw](../femtoclaw-c/LICENSE-mimiclaw).

- [`femtoclaw-c/`](../femtoclaw-c) holds the C reference the host harness compiles: the
  upstream files of that commit, and on top of them the date patch, a new
  `main-date_format.h` and the calls to it, see
  [docs/DateFormat.md](../docs/DateFormat.md). Their upstream folders are part of the file name, with
  a `-` for each `/`, so `main/agent/agent_loop.c` is
  `main-agent-agent_loop.c`.
- [`femtoclaw-cx/`](../femtoclaw-cx) is the CX port, one declaration per
  `nnn-name.cx` file.
- [`femtoclaw-cx.test/`](../femtoclaw-cx.test) holds the tests, as flat files
  named after the test. The `tool-`, `pair-` and `chain-` tests are
  generated from `tests.table`, see the
  [main README](../microagents-cx.tools/README.md).
- `femtoclaw-cx.tools/`, this folder, has the host harness and
  `build-reference.sh`, which rebuilds the upstream tree in `build/` and
  compiles the harness against it.
  `harness.c` feeds the reference inbound messages and clock reads from a
  tape, maps `/spiffs/` to the working directory, sends model requests to
  the backend store and prints outbound messages. The `shim-` headers stand
  in for ESP-IDF and FreeRTOS.

## What is ported

The Anthropic provider path of the agent loop: build the system prompt from
SOUL.md, USER.md, MEMORY.md and the daily notes of the last three days, load
the chat session, call the model with the tool list, run the tools it asks
for, loop until a final answer, save the session and send the reply, with
the skill summary of `skills/` in the system prompt. Six tools are ported:
`get_current_time`, `read_file`, `write_file`, `edit_file`, `list_dir` and
`send_message`. The other five (`web_search`, the three cron tools and
`gpio_control`) stay registered, so the tool list sent to the model is the
reference one, and return
`Error: tool '<name>' is not available in the host build` in both the port
and the harness.

The port cuts where C cuts, and reports each cut in `port-report.txt`: the
channel and chat id of `femto_msg_t`, the id and name of a tool call in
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

Left out: Wi-Fi, Telegram, WebSocket, GPIO, display and button drivers, the
OpenAI provider path, the HTTP CONNECT proxy, NVS, payload logging, the
FreeRTOS task setup, the cron_add input patch (it only changes what cron_add
receives), the HTTP Date fallback of `get_current_time`, and three of the fixed C
buffers: the 16 KB system prompt, the 8 KB tool output and the listing
buffer of `list_dir`.
Every date is written in one format, `yymmdd` and `yymmdd hhmmss` in UTC on
int32 time, see [docs/DateFormat.md](../docs/DateFormat.md).

## File mapping

| Reference file : function | Port file |
|---|---|
| femto_config.h, bus/message_bus.h channel names | 000-configuration-values.cx |
| (new) text building without sprintf | 001-join-strings.cx |
| (new) wrappers: mode, state, byte table, tape | 002 to 022 |
| (new) port-report.txt, the reports of what C passes over | 015-port-report-values.cx, 016-port-report.cx |
| (new) file wrapper | 023-file-read.cx, 024-file-append-open.cx, 025-file-append.cx, 026-file-write.cx |
| (new) directory wrapper, the port of opendir and readdir on SPIFFS | 027-dir-list.cx |
| (new) clock wrapper, the port of `time(NULL)` | 028-clock-now.cx |
| (new) network wrapper | 029-live-net-post.cx, 030-net-post.cx |
| bus/message_bus.h : femto_msg_t | 031-inbound-message.cx |
| bus/message_bus.c : message_bus_pop_inbound (wrapper) | 032-inbound-next.cx |
| bus/message_bus.c : message_bus_pop_inbound, the strncpy into the message | 033-inbound-message-fit.cx |
| cJSON : parse into a tree, print unformatted, GetObjectItem, print_number, the shared JSON layer | 034 to 058 |
| date_format.h : the shared date layer, yymmdd and yymmdd hhmmss on int32 time | 059 to 065 |
| memory/memory_store.c : get_date_str | 066-memory-date-string.cx |
| memory/memory_store.c : memory_read_long_term | 067-memory-read-long-term.cx |
| memory/memory_store.c : memory_read_recent | 068-memory-read-recent.cx |
| (new) fgets into a fixed buffer | 069-skill-read-line.cx |
| skills/skill_loader.c : extract_title | 070-skill-extract-title.cx |
| skills/skill_loader.c : extract_description | 071-skill-extract-description.cx |
| skills/skill_loader.c : skill_loader_build_summary | 072-skill-build-summary.cx |
| agent/context_builder.c : append_file | 073-context-append-file.cx |
| agent/context_builder.c : context_build_system_prompt | 074-context-build-system-prompt.cx |
| memory/session_mgr.c : session_path | 075-session-path.cx |
| memory/session_mgr.c : session_append | 076-session-append.cx |
| memory/session_mgr.c : session_get_history_json | 077-session-history-messages.cx |
| tools/tool_registry.h : femto_tool_t | 078-tool-definition.cx |
| tools/tool_registry.c : tool_registry_init | 079-tool-definitions.cx |
| tools/tool_registry.c : build_tools_json | 080-tools-json.cx |
| harness.c : message_bus_push_outbound | 081-message-bus-push-outbound.cx |
| tools/tool_files.c : validate_path | 082-tool-validate-path.cx |
| tools/tool_files.c : tool_read_file_execute | 083-tool-read-file.cx |
| tools/tool_files.c : tool_write_file_execute | 084-tool-write-file.cx |
| tools/tool_files.c : tool_edit_file_execute | 085-tool-edit-file.cx |
| tools/tool_files.c : tool_list_dir_execute | 086-tool-list-dir.cx |
| tools/tool_send_message.c : tool_send_message_execute | 087-tool-send-message.cx |
| tools/tool_get_time.c : tool_get_time_execute | 088-tool-get-time.cx |
| (new) code tool wrapper, run_cx and check through backendstore tool, see microagents-cx.tools/README.md | 089-live-tool-run.cx, 090-tool-run.cx |
| harness.c : tool stubs | 091-tool-unavailable.cx |
| tools/tool_registry.c : tool_registry_execute | 092-tool-registry-execute.cx |
| llm/llm_proxy.h : llm_tool_call_t | 093-tool-call.cx |
| llm/llm_proxy.h : llm_response_t | 094-llm-reply.cx |
| llm/llm_proxy.c : llm_chat_tools, the strncpy into llm_tool_call_t | 095-llm-tool-call-fit.cx |
| llm/llm_proxy.c : llm_api_url | 096-llm-api-url.cx |
| llm/llm_proxy.c : llm_chat_tools, request body | 097-llm-request-body.cx |
| llm/llm_proxy.c : llm_chat_tools, response parsing | 098-llm-parse-reply.cx |
| llm/llm_proxy.c : llm_chat_tools | 099-llm-chat-tools.cx |
| agent/agent_loop.c : build_assistant_content | 100-agent-assistant-content.cx |
| agent/agent_loop.c : append_turn_context_prompt | 101-agent-turn-context.cx |
| agent/agent_loop.c : build_tool_results | 102-agent-tool-results.cx |
| agent/agent_loop.c : agent_loop_task, one message | 103-agent-process-message.cx |
| agent/agent_loop.c : agent_loop_task, the loop | 104-agent-loop-run.cx |
| main/femto.c : app_main, reduced to start and stop | 105-main.cx |

## Running the port

```
cx femtoclaw-cx ++mode=replay ++tape=tape.txt
cx femtoclaw-cx ++mode=record ++tape=tape.txt ++inbound=inbound.txt ++client=backendstore ++backend=http://127.0.0.1:18080
```

Run it in the directory that holds `spiffs/`, since CX confines file access
to the working directory. `inbound.txt` has one message per line as channel,
chat id and content separated by tabs, with `\n`, `\t` and `\\` escapes.
`live` mode is `record` without the tape.
