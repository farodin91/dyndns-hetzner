package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cruizba/publicip/v2"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"go.yaml.in/yaml/v4"
)

const (
	DefaultTTL      = 180
	PublicIPTimeout = 10
)

var dryRun bool

type Config struct {
	TTL     int      `yaml:"ttl"`
	Zone    string   `yaml:"zone"`
	Records []string `yaml:"records"`
}

func main() {
	dryRun = os.Getenv("HETZNER_DNS_DRY_RUN") == "true"
	if dryRun {
		log.Println("Dry run mode: no changes will be applied")
	}

	apiToken := os.Getenv("HETZNER_DNS_API_TOKEN")
	if apiToken == "" {
		log.Fatal("HETZNER_DNS_API_TOKEN environment variable is required")
	}

	configPath := os.Getenv("HETZNER_DNS_CONFIG_PATH")
	if configPath == "" {
		configPath = "./config.yaml"
	}

	config, err := loadConfig(configPath)
	if err != nil {
		log.Fatal(err)
	}

	client := hcloud.NewClient(hcloud.WithToken(apiToken), hcloud.WithApplication("hetzner-dyndns", "1.0"))
	ctx, _ := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	publicIP, err := getOutboundIP(ctx)
	if err != nil {
		log.Fatalf("Failed to get public IP: %v", err)
	}
	log.Printf("Current public IP: %s", publicIP)
	if publicIP.To4() == nil {
		log.Fatal("Current IPv6 is unsupported")
	}

	// Get zone by name
	zone, _, err := client.Zone.GetByName(ctx, config.Zone)
	if err != nil {
		log.Fatalf("Failed to get zone: %v", err)
	}
	if zone == nil {
		log.Fatalf("Zone %s not found", config.Zone)
	}
	log.Printf("Found zone ID: %d for %s", zone.ID, zone.Name)

	for _, recordName := range config.Records {
		if recordName != "" {
			ensureRecord(ctx, client, zone, recordName, publicIP.String(), config.TTL)
		}
	}
}

func loadConfig(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open config: %w", err)
	}
	defer file.Close()

	yamlData, err := io.ReadAll(file)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(yamlData, &config); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}

	if config.Zone == "" {
		return Config{}, errors.New("zone variable is required")
	}

	if config.TTL == 0 {
		config.TTL = DefaultTTL
	}

	return config, nil
}

func ensureRecord(
	ctx context.Context,
	client *hcloud.Client,
	zone *hcloud.Zone,
	rrsetName, publicIP string,
	ttl int,
) {
	rrset, resp, err := client.Zone.GetRRSetByNameAndType(ctx, zone, rrsetName, hcloud.ZoneRRSetTypeA)
	if err != nil {
		log.Fatalf("Failed to get RRSet: %v", err)
	}
	// hcloud-go returns (nil, resp, nil) on 404; a missing RRSet must
	// fall through to createRecord rather than fatal.
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
		log.Fatalf("Failed to get RRSet with Status %d", resp.StatusCode)
	}

	// Check if RRSet exists and already contains exactly the desired IP
	// and TTL. updateRecord replaces the full record set, so any deviation
	// — a stale value or extra records — triggers an update.
	if rrset != nil && len(rrset.Records) > 0 {
		currentIP := rrset.Records[0]
		log.Printf("Current A record for %s in %s: %s", rrsetName, zone.Name, currentIP)

		recordsMatch := len(rrset.Records) == 1 && publicIP == currentIP.Value
		ttlMatch := rrset.TTL != nil && *rrset.TTL == ttl

		if recordsMatch && ttlMatch {
			log.Println("IP and TTL unchanged, no update needed")
			return
		}

		if !recordsMatch {
			log.Printf("IP changed from %s to %s", currentIP.Value, publicIP)
			updateRecord(ctx, client, zone, rrsetName, publicIP)
		}
		if !ttlMatch {
			changeTTL(ctx, client, zone, rrsetName, ttl)
		}
	} else {
		createRecord(ctx, client, zone, rrsetName, publicIP, ttl)
	}
}

func updateRecord(
	ctx context.Context,
	client *hcloud.Client,
	zone *hcloud.Zone,
	rrsetName, publicIP string,
) {
	if dryRun {
		log.Printf("[dry-run] Would update A record for %s to IP: %s", rrsetName, publicIP)
		return
	}
	log.Printf("A record for %s found, updating RRSet with IP: %s", rrsetName, publicIP)
	_, _, err := client.Zone.SetRRSetRecords(ctx, &hcloud.ZoneRRSet{
		Zone: zone,
		Name: rrsetName,
		Type: hcloud.ZoneRRSetTypeA,
	}, hcloud.ZoneRRSetSetRecordsOpts{
		Records: []hcloud.ZoneRRSetRecord{
			{
				Value: publicIP,
			},
		},
	})
	if err != nil {
		log.Fatalf("Failed to update RRSet: %v", err)
	}
	log.Println("Updated A record successfully")
}

func changeTTL(
	ctx context.Context,
	client *hcloud.Client,
	zone *hcloud.Zone,
	rrsetName string,
	ttl int,
) {
	if dryRun {
		log.Printf("[dry-run] Would update TTL for %s to %d", rrsetName, ttl)
		return
	}
	log.Printf("Updating TTL for %s to %d", rrsetName, ttl)
	_, _, err := client.Zone.ChangeRRSetTTL(ctx, &hcloud.ZoneRRSet{
		Zone: zone,
		Name: rrsetName,
		Type: hcloud.ZoneRRSetTypeA,
	}, hcloud.ZoneRRSetChangeTTLOpts{
		TTL: &ttl,
	})
	if err != nil {
		log.Fatalf("Failed to change TTL for RRSet: %v", err)
	}
	log.Println("Updated TTL successfully")
}

func createRecord(
	ctx context.Context,
	client *hcloud.Client,
	zone *hcloud.Zone,
	rrsetName, publicIP string,
	ttl int,
) {
	if dryRun {
		log.Printf("[dry-run] Would create A record for %s with IP: %s (TTL: %d)", rrsetName, publicIP, ttl)
		return
	}
	log.Printf("A record for %s not found, creating new RRSet with IP: %s", rrsetName, publicIP)
	_, _, err := client.Zone.CreateRRSet(ctx, zone, hcloud.ZoneRRSetCreateOpts{
		Name: rrsetName,
		Type: hcloud.ZoneRRSetTypeA,
		TTL:  new(ttl),
		Records: []hcloud.ZoneRRSetRecord{
			{
				Value: publicIP,
			},
		},
	})
	if err != nil {
		log.Fatalf("Failed to create RRSet: %v", err)
	}
	log.Println("Created A record successfully")
}

func getOutboundIP(ctx context.Context) (net.IP, error) {
	ctx, cancel := context.WithTimeout(ctx, PublicIPTimeout*time.Second)
	defer cancel()
	client := publicip.New()
	result, err := client.Discover(ctx)
	if err != nil {
		return nil, err
	}
	return result.IP, nil
}
