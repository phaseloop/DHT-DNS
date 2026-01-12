package main

import (
	"encoding/json"
	"fmt"

	"github.com/phaseloop/dhtdns"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create <zone_file> ",
	Short: "Create a new zone file",
	Long:  "Create a new zone file with generated key pair and IPNS name",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {

		CreateNewZoneFile()

	},
}

func CreateNewZoneFile() {

	zone, err := dhtdns.NewZone()

	if err != nil {
		panic(err)
	}

	data, _ := json.MarshalIndent(*zone, "", "    ")
	fmt.Println(string(data))

}
