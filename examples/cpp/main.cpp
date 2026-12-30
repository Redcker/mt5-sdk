#include <ctime>
#include <string>
#include "mtsdk.hpp"
#include <iostream>

int main() try {
    mtsdk::Client client(R"({
        "server_name": "Broker-Demo",
        "login": 12345678,
        "password": "YOUR_PASSWORD",
        "api_key": "YOUR_TRIAL_KEY"
    })");
    client.connect();
    const auto equity = client.equity();
    // Read each result before the next client call releases it.
    const auto positions = json_object_array_length(client.positions());
    const auto end = std::time(nullptr);
    const auto query = R"({"from_unix":)" + std::to_string(end - 7 * 86400)
                     + R"(,"to_unix":)" + std::to_string(end) + "}";
    const auto deals = json_object_array_length(client.deals(query.c_str()));
    std::cout << "Equity " << equity << " | open positions " << positions
              << " | deals (7d) " << deals << '\n';
} catch (const std::exception& error) {
    std::cerr << error.what() << '\n';
    return 1;
}
