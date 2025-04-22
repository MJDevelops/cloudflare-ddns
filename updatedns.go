package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/cloudflare/cloudflare-go/v4"
	"github.com/cloudflare/cloudflare-go/v4/dns"
	"github.com/cloudflare/cloudflare-go/v4/option"
)

type RecordResponse struct {
	Result []struct {
		Id         string      `json:"id"`
		Name       string      `json:"name"`
		Type       string      `json:"type"`
		Content    string      `json:"content"`
		Proxiable  bool        `json:"proxiable"`
		Proxied    bool        `json:"proxied"`
		Ttl        json.Number `json:"ttl"`
		CreatedOn  string      `json:"created_on"`
		ModifiedOn string      `json:"modified_on"`
	} `json:"result"`
}

type IP struct {
	Query string
}

type IpEntry struct {
	Ip string `json:"ip"`
}

func UpdateDNS() {
	var jsonData RecordResponse
	var ip IP
	var jsonIp IpEntry

	f, err := os.OpenFile("/home/joel/cloudflare/cloudflare.log", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0755)

	if err != nil {
		return
	}

	defer f.Close()

	jsonFile, err := os.OpenFile("/home/joel/cloudflare/ip.json", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0755)

	if err != nil {
		return
	}

	defer jsonFile.Close()

	jsonBody, err := io.ReadAll(jsonFile)

	if err != nil {
		f.WriteString(fmt.Sprintf("%s\n", err.Error()))
		return
	}

	json.Unmarshal(jsonBody, &jsonIp)

	req, err := http.Get("http://ip-api.com/json/")

	if err != nil {
		f.WriteString(fmt.Sprintf("%s\n", err.Error()))
		return
	}

	body, err := io.ReadAll(req.Body)

	if err != nil {
		f.WriteString(fmt.Sprintf("%s\n", err.Error()))
		return
	}

	json.Unmarshal(body, &ip)

	if ip.Query == jsonIp.Ip {
		f.WriteString(fmt.Sprintf("Public IP (%s) matching, skipping update.\n", ip.Query))
		return
	} else {
		newIp := IpEntry{
			Ip: ip.Query,
		}

		newJson, err := json.Marshal(newIp)

		if err != nil {
			f.WriteString(fmt.Sprintf("%s\n", err.Error()))
			return
		}

		jsonFile.Write(newJson)
	}

	client := cloudflare.NewClient(
		option.WithAPIToken(os.Getenv("CLOUDFLARE_API_TOKEN")),
	)

	zoneId := os.Getenv("CLOUDFLARE_ZONE_ID")

	records, err := client.DNS.Records.List(context.TODO(), dns.RecordListParams{
		ZoneID: cloudflare.F(string(zoneId)),
	})

	if err != nil {
		f.WriteString(fmt.Sprintf("%s\n", err.Error()))
		return
	}

	json.Unmarshal([]byte(records.JSON.RawJSON()), &jsonData)

	for _, record := range jsonData.Result {
		_, err := client.DNS.Records.Edit(
			context.TODO(),
			record.Id,
			dns.RecordEditParams{
				ZoneID: cloudflare.F(zoneId),
				Record: dns.ARecordParam{
					Content: cloudflare.F(ip.Query),
				},
			},
		)

		f.WriteString(fmt.Sprintf("Replaced A Record Content %s with %s for domain %s.\n", record.Content, ip.Query, record.Name))

		if err != nil {
			f.WriteString(fmt.Sprintf("%s\n", err.Error()))
		}
	}
}
