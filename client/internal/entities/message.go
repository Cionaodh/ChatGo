package entities

type Message struct {
	Id       string `json:"id"`
	UserName string `json:"UserName"`
	Body     string `json:"Body"`
}

func (um *Message) String() string {
	return um.UserName + ": " + um.Body
}
