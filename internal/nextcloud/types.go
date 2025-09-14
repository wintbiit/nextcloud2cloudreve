package nextcloud

type User struct {
	Uid         string `db:"uid"`
	DisplayName string `db:"displayname"`
	Data        string `db:"data"`
}

type AccountData struct {
	Displayname struct {
		Value    string `json:"value"`
		Scope    string `json:"scope"`
		Verified string `json:"verified"`
	} `json:"displayname"`
	Email struct {
		Value    string `json:"value"`
		Scope    string `json:"scope"`
		Verified string `json:"verified"`
	} `json:"email"`
	Avatar struct {
		Value    string `json:"value"`
		Scope    string `json:"scope"`
		Verified string `json:"verified"`
	} `json:"avatar"`
}
