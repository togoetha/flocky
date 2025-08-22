package main

import (
	"context"
	"fmt"

	"oamswirly/monitoringapp/config"
	"oamswirly/monitoringapp/wsclient"
	"os"
	"time"
)

func main() {
	argsWithoutProg := os.Args[1:]
	cfgFile := "defaultconfig.json"
	if len(argsWithoutProg) > 0 {
		cfgFile = argsWithoutProg[0]
	}

	config.LoadConfig(cfgFile)
	ctx := context.Background()

	for {
		select {
		case <-ctx.Done():
			//log.Info("Context canceled, stopping monitoring app")
			return
		default:
			fmt.Println("Locally known nodes")
			fmt.Println("_______________________________________")
			basicNodes, _ := wsclient.GetLocallyKnownSvcNodes(config.Cfg.DiscoAPIPort)
			for _, node := range basicNodes {
				fmt.Printf("%s at %s\n", node.Name, node.IP)
			}
			fmt.Println("_______________________________________")
			fmt.Println("")

			fmt.Println("Discovered components")
			fmt.Println("_______________________________________")
			components, _ := wsclient.GetKnownComponentDefs(config.Cfg.RepoAPIPort)
			for concreteCmp, components := range components {
				fmt.Printf("  * Abstract component %s\n", concreteCmp)
				for _, component := range components {
					fmt.Printf("   - %s\n", component)
				}
			}
			fmt.Println("_______________________________________")
			fmt.Println("")

			fmt.Println("Extended node summaries")
			fmt.Println("_______________________________________")
			nodes, _ := wsclient.GetKnownNodeSummaries(config.Cfg.RepoAPIPort)
			for _, node := range nodes {
				traitText := ""
				for _, trait := range node.NodeCaps.Caps.SupportedTraits {
					traitText += trait.Metadata.Name + " "
				}
				fmt.Printf("%s at supporting %s traits and %d workload types\n", node.Name, traitText, len(node.NodeCaps.Caps.SupportedWorkloads))
				if node.NodeCaps.Caps.Resources.CPUStats != nil {
					fmt.Printf("    CPU %d/%d\n", *node.NodeCaps.Caps.Resources.CPUStats.UsageNanoCores, *node.NodeCaps.Caps.Resources.CPUStats.CPUNanoCores)
				}
				if node.NodeCaps.Caps.Resources.MemoryStats != nil {
					fmt.Printf("    Mem %d/%d\n", *node.NodeCaps.Caps.Resources.MemoryStats.UsageBytes, *node.NodeCaps.Caps.Resources.MemoryStats.TotalBytes)
				}
				if node.NodeCaps.Caps.Resources.FsStats != nil {
					fmt.Printf("    Fs %d/%d\n", *node.NodeCaps.Caps.Resources.FsStats.UsedBytes, *node.NodeCaps.Caps.Resources.FsStats.CapacityBytes)
				}
				appsStr := ""
				for _, app := range node.NodeApps.Applications {
					appsStr += app.Metadata.Name + " "
				}
				fmt.Printf("    Running %d apps: %s \n", len(node.NodeApps.Applications), appsStr)
			}
			fmt.Println("_______________________________________")
			fmt.Println("")

			time.Sleep(time.Second * 3)
		}
	}
}
