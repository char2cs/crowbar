package thread

type Usecase struct {
	Creation    Creation
	Retries     Retries
	Reads       Reads
	Edits       Edits
	Surface     Surface
	Structure   Structure
	Prompts     Prompts
	Answers     Answers
	Halts       Halts
	Sessions    Sessions
	Attachments Attachments
	Uploads     Uploads
	Feeds       Feeds
	Artifacts   Artifacts
}
