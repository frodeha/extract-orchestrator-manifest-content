package main

import (
	"fmt"
	"io"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mendersoftware/mender-artifact/areader"
	"github.com/mendersoftware/mender-artifact/handlers"
	"go.yaml.in/yaml/v3"
)

type ManifestContent struct {
	ApiVersion            string                       `yaml:"api_version"`
	Kind                  string                       `yaml:"kind"`
	Name                  string                       `yaml:"name"`
	SystemTypesCompatible []string                     `yaml:"system_types_compatible"`
	ComponentTypes        map[string]ManifestComponent `yaml:"component_types"`
}

func (m ManifestContent) Validate() error {
	validation.ErrorTag = "yaml"
	err := validation.ValidateStruct(
		&m,
		validation.Field(&m.ApiVersion,
			validation.NewStringRule(
				func(apiVersion string) bool { return apiVersion == "mender/v1" },
				"must equal \"mender/v1\"",
			),
		),
		validation.Field(&m.Kind,
			validation.NewStringRule(
				func(kind string) bool { return kind == "manifest" },
				"must equal \"manifest\"",
			),
		),
		validation.Field(&m.Name,
			validation.Required, validation.Length(1, 256),
		),
		validation.Field(&m.SystemTypesCompatible,
			validation.Required, validation.Each(validation.Length(1, 256)),
		),
	)

	if err != nil {
		return err
	}

	for _, component := range m.ComponentTypes {
		err := component.Validate()
		if err != nil {
			return err
		}
	}

	return nil
}

type ManifestComponent struct {
	ArtifactName   string                  `yaml:"artifact_name"`
	ArtifactPath   string                  `yaml:"artifact_path"`
	UpdateStrategy ComponentUpdateStrategy `yaml:"update_strategy"`
}

func (m ManifestComponent) Validate() error {
	return validation.ValidateStruct(
		&m,
		validation.Field(&m.ArtifactName,
			validation.When(m.ArtifactPath == "", validation.Required, validation.Length(1, 256)),
		),
		validation.Field(&m.ArtifactPath,
			validation.Required.When(m.ArtifactName == ""),
		),
		validation.Field(&m.UpdateStrategy),
	)
}

type ComponentUpdateStrategy struct {
	Order int `yaml:"order"`
}

func (c ComponentUpdateStrategy) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.Order,
			validation.Required, validation.Min(1), validation.Max(200),
		),
	)
}

func extractManifestContent(artifact io.Reader) (ManifestContent, error) {
	var storer ManifestStorer
	reader := areader.NewReader(artifact)
	moduleImage := handlers.NewModuleImage(OrchestratorManifestUpdateModuleName)
	moduleImage.SetUpdateStorerProducer(&storer)
	err := reader.RegisterHandler(moduleImage)
	if err != nil {
		return ManifestContent{}, fmt.Errorf("failed to register update module handler: %w", err)
	}

	err = reader.ReadArtifact()
	if err != nil {
		return ManifestContent{}, fmt.Errorf("failed to read artifact: %w", err)
	}

	var (
		artifactContainsOrchestratorManifest = false
		artifactContainsOtherUpdates         = false
	)

	for _, u := range reader.GetUpdates() {
		if u.Type != nil && *u.Type == OrchestratorManifestUpdateModuleName {
			artifactContainsOrchestratorManifest = true
		} else {
			artifactContainsOtherUpdates = true
		}
	}

	if !artifactContainsOrchestratorManifest {
		return ManifestContent{}, fmt.Errorf("artifact does not contain orchestrator manifest")
	}

	if artifactContainsOtherUpdates {
		return ManifestContent{}, fmt.Errorf("artifacts with orchestrator manifests can only contain manifests")
	}

	var content ManifestContent
	err = yaml.Unmarshal(storer.buf, &content)
	if err != nil {
		return ManifestContent{}, fmt.Errorf("failed to parse manifest yaml content: %w", err)
	}

	err = content.Validate()
	if err != nil {
		return ManifestContent{}, fmt.Errorf("invalid manifest yaml content: %w", err)
	}

	return content, nil
}
