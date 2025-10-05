package builder

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/varunpanyam/wf-code-builder/types"
)

func HandleBuld(req types.BuildRequest) {
	log.Printf("[Builder] Starting build for %s with command: %s\n",
		req.Payload.ProjectGithubUrl,
		req.Payload.BuildCommand,
	)

	buildDir := filepath.Join("tmp_builds", req.BuildID)
	err := os.MkdirAll(buildDir, 0755)
	if err != nil {
		log.Printf("[Builder] Failed to create build dir: %v\n", err)
		return
	}

	cmd := exec.Command("git", "clone", req.Payload.ProjectGithubUrl, buildDir)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Printf("[Builder] Git clone failed: %v\n", err)
		return
	}

	cmd = exec.Command("sh", "-c", req.Payload.BuildCommand)
	cmd.Dir = buildDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Printf("[Builder] Build command failed: %v\n", err)
		return
	}

	outPath := filepath.Join(buildDir, req.Payload.BuildOutDir)
	log.Printf("[Builder] Build completed! Artifacts should be in: %s\n", outPath)
}
