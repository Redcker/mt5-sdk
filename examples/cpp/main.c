#include "mtsdk.h"
#include <stdio.h>

int main(void) {
    json_object *cfg = json_object_new_object();
    json_object_object_add(cfg, "server_name", json_object_new_string("Broker-Demo"));
    json_object_object_add(cfg, "login", json_object_new_int64(12345678));
    json_object_object_add(cfg, "password", json_object_new_string("YOUR_PASSWORD"));
    json_object_object_add(cfg, "api_key", json_object_new_string("YOUR_TRIAL_KEY"));
    mts_client *client = mts_new(json_object_to_json_string(cfg));
    json_object_put(cfg);
    json_object *a = mts_connect(client) ? mts_account(client) : NULL;
    int synced = a && json_object_get_boolean(json_object_object_get(a, "synced"));
    if (synced) {
        puts(json_object_to_json_string(json_object_object_get(a, "equity")));
    } else {
        fputs(a ? "Sync pending" : mts_error(client), stderr);
    }
    mts_close(client);
    return synced ? 0 : 1;
}
