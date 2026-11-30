#pragma once

/* The code tools of codingbench, run_cx and check. Patched into the
 * reference: they are registered only when code_tool_enabled says so, and
 * the host harness serves their output from the tool-run records of the
 * tape, so the reference runs no cx. */

#include <stdbool.h>
#include <stddef.h>
#include "esp_err.h"

bool code_tool_enabled(const char *name);
const char *code_tool_prompt_lines(void);
esp_err_t tool_run_cx_execute(const char *input_json, char *output, size_t output_size);
esp_err_t tool_check_execute(const char *input_json, char *output, size_t output_size);
