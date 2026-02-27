package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/mendersoftware/mender-artifact/artifact"
	"github.com/mendersoftware/mender-artifact/handlers"
)

type ManifestStorer struct {
	buf []byte
}

func (m *ManifestStorer) NewUpdateStorer(updateType *string, n int) (handlers.UpdateStorer, error) {
	if updateType == nil || *updateType != OrchestratorManifestUpdateModuleName {
		return nil, fmt.Errorf("unexpected update type passed to manifest storer")
	}

	if n != 0 {
		return nil, fmt.Errorf("only one orchestrator manifest can be included per artifact")
	}

	return m, nil
}

func (u *ManifestStorer) Initialize(artifact.HeaderInfoer, artifact.HeaderInfoer, handlers.ArtifactUpdateHeaders) error {
	// Ignore: Called as soon as all headers all collected.
	return nil
}

func (u *ManifestStorer) PrepareStoreUpdate() error {
	// Ignore: Called before storing any file for this UpdateStorer
	return nil
}

func (u *ManifestStorer) StoreUpdate(r io.Reader, info os.FileInfo) error {
	if info.Size() > OrchestratorManifestContentMaxSize {
		return errors.New("")
	}

	u.buf = make([]byte, info.Size())
	_, err := io.ReadFull(r, u.buf)
	if err != nil {
		return err
	}

	return nil
}

func (u *ManifestStorer) FinishStoreUpdate() error {
	// Called after all files have been stored, even if there 	was an error
	return nil
}
