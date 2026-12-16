package bot

import (
	"encoding/json"
	"errors"

	"github.com/webnice/tba/v11/types"
)

// GetChatRequest Параметры вызова GetChat.
type GetChatRequest struct {
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевой супергруппы или канала в формате @username.
	ChatID types.ChatID `json:"chat_id"`
}

// GetChat Получение информации о чате. При успехе возвращает информацию о чате.
func (api *API) GetChat(req GetChatRequest) (ret types.ChatFullInfo, err error) {
	const methodName = "getChat"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetChatMemberRequest Параметры вызова GetChatMember.
type GetChatMemberRequest struct {
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевой супергруппы или канала в формате @username.
	ChatID types.ChatID `json:"chat_id"`
	// UserID Уникальный идентификатор целевого пользователя.
	UserID int64 `json:"user_id"`
}

// GetChatMember Получение информации об участнике чата. При успехе возвращает
// информацию об участнике чата.
func (api *API) GetChatMember(req GetChatMemberRequest) (ret types.ChatMember, err error) {
	const methodName = "getChatMember"
	var raw json.RawMessage

	// Получение сырого ответа: результат — union-объект.
	if err = api.doRequest(api.ctx, methodName, req, &raw); err != nil {
		return
	}
	// Разбор union-объекта по полю status.
	if ret, err = types.UnmarshalChatMember(raw); err != nil {
		err = catalog.Decode.Bind(methodName, err.Error())
	}

	return
}

// LeaveChatRequest Параметры вызова LeaveChat.
type LeaveChatRequest struct {
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевой супергруппы или канала в формате @username.
	ChatID types.ChatID `json:"chat_id"`
}

// LeaveChat Выход бота из чата. При успехе возвращает true.
func (api *API) LeaveChat(req LeaveChatRequest) (err error) {
	const methodName = "leaveChat"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// GetUserProfilePhotosRequest Параметры вызова GetUserProfilePhotos.
type GetUserProfilePhotosRequest struct {
	// UserID Уникальный идентификатор целевого пользователя.
	UserID int64 `json:"user_id"`
	// Offset Порядковый номер первого фото для возврата.
	Offset *int32 `json:"offset,omitempty"`
	// Limit Ограничивает количество получаемых фотографий; допустимые значения: 1-100.
	Limit *int32 `json:"limit,omitempty"`
}

// GetUserProfilePhotos Получение фотографий профиля пользователя. При успехе
// возвращает фотографии профиля.
func (api *API) GetUserProfilePhotos(req GetUserProfilePhotosRequest) (ret types.UserProfilePhotos, err error) {
	const methodName = "getUserProfilePhotos"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetFileRequest Параметры вызова GetFile.
type GetFileRequest struct {
	// FileID Идентификатор файла, о котором нужно получить информацию.
	FileID string `json:"file_id"`
}

// Validate Проверка обязательных полей запроса.
func (r GetFileRequest) Validate() (err error) {
	const errEmptyFileID = "параметр file_id не может быть пустым"

	if r.FileID == "" {
		err = errors.New(errEmptyFileID)
	}

	return
}

// GetFile Получение информации о файле. При успехе возвращает информацию о файле.
func (api *API) GetFile(req GetFileRequest) (ret types.File, err error) {
	const methodName = "getFile"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}
