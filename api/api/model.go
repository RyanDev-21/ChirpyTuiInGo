package api

import (
	"time"

	"github.com/RyanDev-21/api/user"
	"github.com/google/uuid"
)

type CreateUsersParameters struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// need singup route
// need login
// messages fetch
// friends fetch
// requests fetch
// and handle ws event
// and handle the refersh token logic
// noti ?
// alright let's do the singleton auth

type FriendMetaData struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
}

type requestLogIn struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ResponseReqList struct {
	PendingIDsList map[uuid.UUID]FriendMetaData `json:"pending_ids"`
	RequestIDsList map[uuid.UUID]FriendMetaData `json:"request_ids"`
}

type ResponseFriListStruct struct {
	FriendList []FriendMetaData `json:"id_list"`
}

type ResponseForAddFriend struct { // for add friend res
	ReqID uuid.UUID `json:"req_id"`
}
type FoundUserListRes struct {
	UserList []user.User `json:"user_list"`
}

type responseType struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}
