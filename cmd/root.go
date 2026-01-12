package main

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "dhtdns",
	Short: "DHT-DNS manager",
	Long:  "DHT-DNS manager is a tool to create and manage IPNS (InterPlanetary Name System) records with special metadata to be used as distributed DNS system",
}
