package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/RyanDev-21/api/auth"
	"github.com/RyanDev-21/api/user"
	"github.com/google/uuid"
)

type APIService interface {
	SignUp(body *CreateUsersParameters) error
	LogIn(email string, password string) error
	GetFriends() (*[]ResponseFriListStruct, error)
	GetRequestLists() (*[]ResponseReqList, error)
	SearchUsers(searchStr string) (*uuid.UUID, error)
}

type apiConfig struct {
	APIURL string
	auth   auth.AuthItf
	user   user.UserItf
	client http.Client
}

func CreateAPIService(auth auth.AuthItf) APIService {
	return apiConfig{
		APIURL: "localhost:8080/api",
		auth:   auth,
		client: http.Client{},
	}
}

// need to make custom request function
func (api apiConfig) SignUp(body *CreateUsersParameters) error {
	jsonData, err := json.Marshal(body)
	if err != nil {
		return err
	}
	request, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/%s", api.APIURL, "users"), bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	res, err := api.client.Do(request)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	user := &user.User{}
	derr := json.NewDecoder(res.Body).Decode(user)
	if derr != nil {
		return err
	}
	api.user.SaveUserDetails(user)
	return nil
}

func (api apiConfig) LogIn(email string, password string) error {
	jsonData, err := json.Marshal(requestLogIn{
		Email:    email,
		Password: password,
	})
	if err != nil {
		return err
	}
	r, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/%s", api.APIURL, "login"), bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	res, err := api.client.Do(r)
	if err != nil {
		return err
	}
	info := &responseType{}
	derr := json.NewDecoder(res.Body).Decode(info)
	if derr != nil {
		return derr
	}
	api.auth.SaveTokens(auth.Tokens{
		AccessToken:  info.Token,
		RefreshToken: info.RefreshToken,
	})
	return nil
}

func (api apiConfig) GetFriends() (*[]ResponseFriListStruct, error) {
	return nil, nil
}

func (api apiConfig) GetRequestLists() (*[]ResponseReqList, error) {
	// get token from auth
	return nil, nil
}

func (api apiConfig) AddFriend(otherUserID uuid.UUID) (*uuid.UUID, error) {
	// get token from auth
	return nil, nil
}

func (api apiConfig) SearchUsers(searchStr string) (*uuid.UUID, error) {
	return nil, nil
}
