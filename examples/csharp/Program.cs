using MtSdk;

var config = new {
    server_name = "Broker-Demo",
    login = 12345678,
    password = "YOUR_PASSWORD",
    api_key = "YOUR_TRIAL_KEY"
};

using var client = new Client(
    System.Text.Json.JsonSerializer.Serialize(config));
client.Connect();
var account = client.Account();
if (!account.Synced)
    throw new InvalidOperationException("Account synchronization pending");

var end = DateTimeOffset.UtcNow.ToUnixTimeSeconds();
var deals = client.Deals(new { from_unix = end - 7 * 86400, to_unix = end });
var positions = client.Positions();
Console.WriteLine($"Equity {account.Equity} | open positions {positions.GetArrayLength()} | deals (7d) {deals.GetArrayLength()}");
