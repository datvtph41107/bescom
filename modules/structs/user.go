package structs

type PublicProfile struct {
	Username        string `json:"username"`
	DisplayName     string `json:"displayName"`
	Bio             string `json:"bio"`
	Website         string `json:"website"`
	TwitterUsername string `json:"twitterUsername"`
	GithubUsername  string `json:"githubUsername"`
}
