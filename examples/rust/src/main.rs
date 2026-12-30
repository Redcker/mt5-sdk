use mtsdk::Client;

fn main() -> mtsdk::Result<()> {
    let config = mtsdk::json!({
        "server_name": "Broker-Demo",
        "login": 12345678,
        "password": "YOUR_PASSWORD",
        "api_key": "YOUR_TRIAL_KEY"
    });
    let client = Client::new(&config.to_string())?;
    client.connect()?;
    let account = client.account()?;
    if account["synced"] != true {
        return Err("Account synchronization pending".into());
    }
    let end = std::time::UNIX_EPOCH
        .elapsed()
        .map_err(|e| e.to_string())?
        .as_secs();
    let deals = client.deals(&mtsdk::json!({"from_unix": end - 7 * 86400, "to_unix": end}))?;
    let positions = client.positions()?;
    println!(
        "Equity {} | open positions {} | deals (7d) {}",
        account["equity"],
        positions.as_array().ok_or("Invalid positions")?.len(),
        deals.as_array().ok_or("Invalid deals")?.len()
    );
    Ok(())
}
