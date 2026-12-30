import sdk from '../../sdk-dist/bindings/node/index.cjs';

const client = new sdk.Client({
  server_name: 'Broker-Demo',
  login: 12345678,
  password: 'YOUR_PASSWORD',
  api_key: 'YOUR_TRIAL_KEY',
});

try {
  client.connect();
  const account = client.account();
  if (!account.synced) throw new Error('Account synchronization pending');

  const end = Math.floor(Date.now() / 1000);
  const deals = client.deals({ from_unix: end - 7 * 86400, to_unix: end });
  const positions = client.positions();
  console.log('Equity', account.equity, '| open positions', positions.length, '| deals (7d)', deals.length);
} finally {
  client.close();
}
