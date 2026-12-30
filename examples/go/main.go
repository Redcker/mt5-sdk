// Command mt5-trial reads one account and the last seven days of history.
package main

import (
	"fmt"
	mt "github.com/Redcker/mt5sdk-go"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run() error {
	sdk, err := mt.Open("")
	if err != nil {
		return err
	}
	v := sdk.Version()
	fmt.Printf("MT SDK %s | %s | read-only %t\n", v.SDKVersion, v.Edition, v.ReadOnly)
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		return nil
	}
	cfg := mt.Config{
		Server:           "Broker-Demo",
		Login:            12345678,
		Password:         "YOUR_PASSWORD",
		APIKey:           "YOUR_TRIAL_KEY",
		ConnectTimeoutMS: 45000,
	}
	c, err := sdk.NewClient(cfg)
	if err != nil {
		return err
	}
	defer c.Close()
	if err = c.Connect(); err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	a, err := c.Account()
	if err != nil {
		return fmt.Errorf("account: %w", err)
	}
	if !a.Synced {
		return fmt.Errorf("account synchronization pending")
	}
	fmt.Printf("Balance %.2f | equity %.2f\n", a.Balance, a.Equity)
	ps, err := c.Positions()
	if err != nil {
		return fmt.Errorf("positions: %w", err)
	}
	end := time.Now()
	q := mt.History{FromUnix: end.Add(-7 * 24 * time.Hour).Unix(), ToUnix: end.Unix()}
	deals, err := c.Deals(q)
	if err != nil {
		return fmt.Errorf("deals: %w", err)
	}
	orders, err := c.HistoryOrders(q)
	if err != nil {
		return fmt.Errorf("history orders: %w", err)
	}
	fmt.Printf("Open positions %d | deals %d | historical orders %d\n", len(ps), len(deals), len(orders))
	if len(deals) > 0 {
		sample := deals[0]
		fmt.Printf("Sample deal %d | SL %g | TP %g | reason %s\n", sample.DealTicket, sample.SL, sample.TP, sample.ReasonName)
	}
	return nil
}
