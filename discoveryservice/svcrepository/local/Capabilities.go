package local

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"oamswirly/common/oam"
	"time"

	log "github.com/sirupsen/logrus"
)

var capsProviders map[string]string
var applicationProviders map[string]string

/*type CapsScanner interface {
	Scan() (oam.NodeCapsContent, error)
}*/

func Init() {
	capsProviders = make(map[string]string)
	applicationProviders = make(map[string]string)
}

var LocalCaps oam.NodeCapsContent
var LocalApps oam.NodeApps

func SyncLocalCapabilities(ctx context.Context) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				LocalApps, _ = GetApplicationsSummary()
				LocalCaps, _ = GetCapabilitiesSummary()
				time.Sleep(time.Second)
			}
		}
	}()
}

func GetCapabilitiesSummary() (oam.NodeCapsContent, error) {
	totalCaps := &oam.NodeCapsContent{
		Time:               time.Now(),
		SupportedTraits:    []oam.TraitDef{},
		SupportedWorkloads: []oam.WorkloadDef{},
	}

	for _, port := range capsProviders {
		response, err := http.Get(fmt.Sprintf("http://localhost:%s/listCapabilities", port))
		providerCaps := oam.NodeCapsContent{}
		if err != nil {
			log.Errorf("GetCapabilitiesSummary GET error on port %s %v", port, err)
			return *totalCaps, err
		}

		err = json.NewDecoder(response.Body).Decode(&providerCaps)
		if err != nil {
			log.Errorf("GetCapabilitiesSummary JSON error %v", err)
			return *totalCaps, err
		}
		oam.MergeCapsContent(totalCaps, providerCaps)

		response.Body.Close()
	}
	return *totalCaps, nil
}

func GetApplicationsSummary() (oam.NodeApps, error) {
	totalApps := oam.NodeApps{
		Time: time.Now(),
	}
	for _, port := range applicationProviders {
		response, err := http.Get(fmt.Sprintf("http://localhost:%s/getDeployedComponents", port))
		providerApps := []oam.SubApplication{}
		if err != nil {
			log.Errorf("GetApplicationsSummary GET error on port %s %v", port, err)
			return totalApps, err
		}

		err = json.NewDecoder(response.Body).Decode(&providerApps)
		if err != nil {
			log.Errorf("GetApplicationsSummary JSON error %v", err)
			return totalApps, err
		}
		totalApps.Applications = append(totalApps.Applications, providerApps...)

		response.Body.Close()
	}
	return totalApps, nil
}

func RegisterCapabilitiesProvider(name string, endpoint string) {
	capsProviders[name] = endpoint
}

func RegisterAppsProvider(name string, endpoint string) {
	applicationProviders[name] = endpoint
}
