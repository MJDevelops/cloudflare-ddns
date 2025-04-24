package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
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

const IP_PATH string = "/app/config/ip.json"

func UpdateDNS() {
	var jsonData RecordResponse
	var ip IP
	var jsonIp IpEntry
	var jsonFile *os.File

	log.SetFlags(log.Ldate | log.Ltime)

	f, err := os.OpenFile("/app/config/cloudflare.log", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0755)
	if err != nil {
		return
	}

	defer f.Close()

	if _, err := os.Stat(IP_PATH); errors.Is(err, os.ErrNotExist) {
		jsonFile, err = os.OpenFile(IP_PATH, os.O_RDWR|os.O_CREATE, 0755)
		if err != nil {
			return
		}
	} else {
		jsonFile, err = os.OpenFile(IP_PATH, os.O_RDWR, 0755)
		if err != nil {
			return
		}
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
		message := fmt.Sprintf("Public IP (%s) matching, skipping update.\n", ip.Query)
		f.WriteString(message)
		log.Print(message)
		return
	} else {
		jsonFile.Truncate(0)

		newIp := IpEntry{
			Ip: ip.Query,
		}

		newJson, err := json.Marshal(newIp)

		if err != nil {
			errorMessage := fmt.Sprintf("%s\n", err.Error())
			f.WriteString(errorMessage)
			log.Print(errorMessage)
			return
		}

		jsonFile.Write(newJson)
	}
	client := cloudflare.NewClient(
		option.WithAPIToken(EscapeQuotation(os.Getenv("CLOUDFLARE_API_TOKEN"))),
	)

	zoneId := EscapeQuotation(os.Getenv("CLOUDFLARE_ZONE_ID"))

	records, err := client.DNS.Records.List(context.TODO(), dns.RecordListParams{
		ZoneID: cloudflare.F(string(zoneId)),
	})

	if err != nil {
		errorMessage := fmt.Sprintf("%s\n", err.Error())
		f.WriteString(errorMessage)
		log.Print(errorMessage)
		return
	}

	json.Unmarshal([]byte(records.JSON.RawJSON()), &jsonData)

	if jsonData.Result[0].Content == ip.Query {
		message := fmt.Sprintf("A Record content matching Public IP (%s), skipping Update.\n", ip.Query)
		f.WriteString(message)
		log.Print(message)
		return
	}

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

		recordStatus := fmt.Sprintf("Replaced A Record Content %s with %s for domain %s.\n", record.Content, ip.Query, record.Name)
		f.WriteString(recordStatus)
		log.Print(recordStatus)

		if err != nil {
			errorMessage := fmt.Sprintf("%s\n", err.Error())
			f.WriteString(errorMessage)
			log.Print(errorMessage)
			return
		}
	}
}
