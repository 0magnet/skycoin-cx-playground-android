#include "tool_get_time.h"
#include "mimi_config.h"
#include "proxy/http_proxy.h"

#include <string.h>
#include <stdlib.h>
#include <time.h>
#include <sys/time.h>
#include "esp_log.h"
#include "esp_http_client.h"
#include "esp_crt_bundle.h"
#include "date_format.h"

static const char *TAG = "tool_time";

/* Parse "Sat, 01 Feb 2025 10:25:00 GMT" → set system clock, return yymmdd hhmmss */
static bool parse_and_set_time(const char *date_str, char *out, size_t out_size)
{
    int32_t t;
    if (!date_parse_http(date_str, &t)) return false;

    struct timeval tv = { .tv_sec = t };
    settimeofday(&tv, NULL);

    date_format_timestamp(t, out, out_size);
    return true;
}

/* Fetch time via proxy: HEAD request to api.telegram.org, parse Date header */
static esp_err_t fetch_time_via_proxy(char *out, size_t out_size)
{
    proxy_conn_t *conn = proxy_conn_open("api.telegram.org", 443, 10000);
    if (!conn) return ESP_ERR_HTTP_CONNECT;

    const char *req =
        "HEAD / HTTP/1.1\r\n"
        "Host: api.telegram.org\r\n"
        "Connection: close\r\n\r\n";

    if (proxy_conn_write(conn, req, strlen(req)) < 0) {
        proxy_conn_close(conn);
        return ESP_ERR_HTTP_WRITE_DATA;
    }

    char buf[1024];
    int total = 0;
    while (total < (int)sizeof(buf) - 1) {
        int n = proxy_conn_read(conn, buf + total, sizeof(buf) - 1 - total, 10000);
        if (n <= 0) break;
        total += n;
        buf[total] = '\0';
        if (strstr(buf, "\r\n\r\n")) break;
    }
    proxy_conn_close(conn);

    /* Find Date header */
    char *date_hdr = strcasestr(buf, "\r\nDate: ");
    if (!date_hdr) return ESP_ERR_NOT_FOUND;
    date_hdr += 8;

    char *eol = strstr(date_hdr, "\r\n");
    if (!eol) return ESP_ERR_NOT_FOUND;

    char date_val[64];
    size_t dlen = eol - date_hdr;
    if (dlen >= sizeof(date_val)) return ESP_ERR_NOT_FOUND;
    memcpy(date_val, date_hdr, dlen);
    date_val[dlen] = '\0';

    if (!parse_and_set_time(date_val, out, out_size)) return ESP_FAIL;
    return ESP_OK;
}

/* Event handler that captures the Date response header */
typedef struct {
    char date_val[64];
} time_header_ctx_t;

/**
 * HTTP event handler that captures the "Date" response header.
 *
 * esp_http_client_get_header() only accesses request headers, so response
 * headers must be captured here during HTTP_EVENT_ON_HEADER events.
 * The Date value is copied into the time_header_ctx_t provided via user_data.
 */
static esp_err_t time_http_event_handler(esp_http_client_event_t *evt)
{
    time_header_ctx_t *ctx = evt->user_data;
    if (evt->event_id == HTTP_EVENT_ON_HEADER) {
        if (strcasecmp(evt->header_key, "Date") == 0 && ctx) {
            strncpy(ctx->date_val, evt->header_value, sizeof(ctx->date_val) - 1);
            ctx->date_val[sizeof(ctx->date_val) - 1] = '\0';
        }
    }
    return ESP_OK;
}

/* Fetch time via direct HTTPS */
static esp_err_t fetch_time_direct(char *out, size_t out_size)
{
    time_header_ctx_t ctx = {0};

    esp_http_client_config_t config = {
        .url = "https://api.telegram.org/",
        .method = HTTP_METHOD_HEAD,
        .timeout_ms = 10000,
        .crt_bundle_attach = esp_crt_bundle_attach,
        .event_handler = time_http_event_handler,
        .user_data = &ctx,
    };

    esp_http_client_handle_t client = esp_http_client_init(&config);
    if (!client) return ESP_FAIL;

    esp_err_t err = esp_http_client_perform(client);
    esp_http_client_cleanup(client);

    if (err != ESP_OK) return err;
    if (ctx.date_val[0] == '\0') return ESP_ERR_NOT_FOUND;

    if (!parse_and_set_time(ctx.date_val, out, out_size)) return ESP_FAIL;
    return ESP_OK;
}

esp_err_t tool_get_time_execute(const char *input_json, char *output, size_t output_size)
{
    ESP_LOGI(TAG, "Fetching current time...");

    esp_err_t err;
    if (http_proxy_is_enabled()) {
        err = fetch_time_via_proxy(output, output_size);
    } else {
        err = fetch_time_direct(output, output_size);
    }

    if (err == ESP_OK) {
        ESP_LOGI(TAG, "Time: %s", output);
    } else {
        snprintf(output, output_size, "Error: failed to fetch time (%s)", esp_err_to_name(err));
        ESP_LOGE(TAG, "%s", output);
    }

    return err;
}
