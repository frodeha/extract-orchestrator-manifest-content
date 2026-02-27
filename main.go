package main

import (
	"fmt"
	"os"
	"strings"
)

const (
	OrchestratorManifestUpdateModuleName = "mender-orchestrator-manifest"
	OrchestratorManifestContentMaxSize   = 1024 * 1024 // 1MiB :shrug:
)

func main() {
	artifacts := []string{
		"manifest-v1.mender",
		"manifest-v2.mender",
		"manifest-v3.mender",
		"mender-demo-artifact-3.8.2.mender",
	}

	for _, a := range artifacts {
		fmt.Printf("Extracting manifest content from artifact: %s...\n", a)
		r, err := os.Open(a)
		if err != nil {
			fmt.Printf("Failed to open %s: %s", a, err)
			continue
		}

		manifestContent, err := extractManifestContent(r)
		if err != nil {
			fmt.Printf("Failed to extract manifest content from %s: %s\n", a, err)
			continue
		}

		fmt.Printf("```\n")
		fmt.Printf("API version: %s\n", manifestContent.ApiVersion)
		fmt.Printf("Kind: %s\n", manifestContent.Kind)
		fmt.Printf("Name: %s\n", manifestContent.Name)
		fmt.Printf("System types compatible: [%s]\n", strings.Join(manifestContent.SystemTypesCompatible, ","))
		fmt.Printf("Components:\n")
		for t, c := range manifestContent.ComponentTypes {
			fmt.Printf("  Type: %s\n", t)
			fmt.Printf("  Artifact name: %s\n", c.ArtifactName)
			fmt.Printf("  Artifact path: %s\n", c.ArtifactPath)
			fmt.Printf("  Update order: %d\n", c.UpdateStrategy.Order)
		}
		fmt.Printf("```\n\n")
	}
}
