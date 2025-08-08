package telegram

type Update struct {
	ID           int               `json:"update_id"`
	Message      *IncomingMessage  `json:"message"`
	MyChatMember *ChatMemberUpdate `json:"my_chat_member"`
	ChatMember   *ChatMemberUpdate `json:"chat_member"`
}

type ChatMemberUpdate struct {
	Chat          Chat       `json:"chat"`
	From          User       `json:"from"`
	NewChatMember ChatMember `json:"new_chat_member"`
	OldChatMember ChatMember `json:"old_chat_member"`
	Date          int        `json:"date"`
}

type ChatMember struct {
	User   User   `json:"user"`
	Status string `json:"status"`
}

type UpdatesResponse struct {
	Ok     bool     `json:"ok"`
	Result []Update `json:"result"`
}

type IncomingMessage struct {
	Text string `json:"text"`
	From User   `json:"from"`
	Chat Chat   `json:"chat"`
}

type User struct {
	ID        int    `json:"id"`
	IsBot     bool   `json:"is_bot"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
}

type Chat struct {
	ID    int    `json:"id"`
	Type  string `json:"type"`
	Title string `json:"title"`
}
