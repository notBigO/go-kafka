package types

type CollectPayload struct {
	ProjectGithubUrl string `json:"project_github_url"`
	BuildCommand     string `json:"build_command"`
	BuildOutDir      string `json:"build_out_dir"`
}

type BuildRequest struct {
	BuildID string         `json:"build_id"`
	Payload CollectPayload `json:"payload"`
}
