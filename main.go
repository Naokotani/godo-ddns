package main

import (
	"context"
	"fmt"
	"github.com/BurntSushi/toml"
	"io"
	"net/http"

	"github.com/digitalocean/godo"
)

type Cfg struct {
	Token      string `toml:"api_token"`
	Domain     string `toml:"domain"`
	SubDomain  string `toml:"subdomain"`
	RecordType string `toml:"record_type"`
}

func main() {
	resp, err := http.Get("https://api.ipify.org")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	publicIp, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error: Couldn't get public ip")
		panic(err)
	}

	var cfg Cfg
	const cfgFileName string = "config.toml"

	toml.DecodeFile(cfgFileName, &cfg)

	client := godo.NewFromToken(cfg.Token)
	ctx := context.TODO()

	opt := &godo.ListOptions{
		Page:    1,
		PerPage: 200,
	}

	domains, _, err := client.Domains.Records(ctx, cfg.Domain, opt)

	if err != nil {
		fmt.Printf("Error getting domains: %s\n", err)
	}

	var record_id int
	for _, d := range domains {
		if d.Name == cfg.SubDomain {
			record_id = d.ID
		}
	}

	if record_id == 0 {
		panic("Error: Coulnd't get dns record id.")
	}

	record, _, err := client.Domains.Record(ctx, cfg.Domain, record_id)

	if err != nil {
		panic("Could not fetch domain record.")
	}

	if record.Data != string(publicIp) {
		editRequest := &godo.DomainRecordEditRequest{
			Type: cfg.RecordType,
			Name: cfg.SubDomain,
			Data: string(publicIp),
		}

		domainRecord, _, err := client.Domains.EditRecord(ctx, cfg.Domain, record_id, editRequest)

		if err != nil {
			fmt.Printf("Error editing record: %s\n", err)
		}

		fmt.Printf("IP is now '%s' for '%s' subdomain of '%s'\n", domainRecord.Data, domainRecord.Name, cfg.Domain)
	} else {
		fmt.Println("Domain record matches public IP.")
	}
}
