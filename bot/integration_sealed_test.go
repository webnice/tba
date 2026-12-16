package bot

import (
	"reflect"
	"testing"
)

// Список методов Bot API, работоспособность которых подтверждена
// интеграционными тестами библиотеки (реальные вызовы Telegram через
// шлюз tg.webdesk.ru, аккаунты @kallisto2000 и @monoflash).
//
// СТРОГОЕ ПРАВИЛО: для методов этого списка юнит-тесты НЕ ИЗМЕНЯТЬ и не
// удалять. Гарантия работоспособности методов списка — пройденное
// интеграционное тестирование; повторные интеграционные прогоны для них
// запрещены. Пополнение списка — только после успешного интеграционного
// теста нового метода (реестр: проект webnice-tba, файл
// тестовая-интеграция/tested-methods.json).
var integrationSealedMethods = map[string]string{
	"addStickerToSet":                   "AddStickerToSet",
	"answerCallbackQuery":               "AnswerCallbackQuery",
	"banChatMember":                     "BanChatMember",
	"closeForumTopic":                   "CloseForumTopic",
	"closeGeneralForumTopic":            "CloseGeneralForumTopic",
	"copyMessage":                       "CopyMessage",
	"copyMessages":                      "CopyMessages",
	"createChatInviteLink":              "CreateChatInviteLink",
	"createForumTopic":                  "CreateForumTopic",
	"createInvoiceLink":                 "CreateInvoiceLink",
	"createNewStickerSet":               "CreateNewStickerSet",
	"deleteAllMessageReactions":         "DeleteAllMessageReactions",
	"deleteBusinessMessages":            "DeleteBusinessMessages",
	"deleteChatPhoto":                   "DeleteChatPhoto",
	"deleteForumTopic":                  "DeleteForumTopic",
	"deleteMessage":                     "DeleteMessage",
	"deleteMessageReaction":             "DeleteMessageReaction",
	"deleteMessages":                    "DeleteMessages",
	"deleteStickerFromSet":              "DeleteStickerFromSet",
	"deleteStickerSet":                  "DeleteStickerSet",
	"deleteStory":                       "DeleteStory",
	"deleteWebhook":                     "DeleteWebhook",
	"editChatInviteLink":                "EditChatInviteLink",
	"editForumTopic":                    "EditForumTopic",
	"editGeneralForumTopic":             "EditGeneralForumTopic",
	"editMessageCaption":                "EditMessageCaption",
	"editMessageChecklist":              "EditMessageChecklist",
	"editMessageLiveLocation":           "EditMessageLiveLocation",
	"editMessageMedia":                  "EditMessageMedia",
	"editMessageReplyMarkup":            "EditMessageReplyMarkup",
	"editMessageText":                   "EditMessageText",
	"editStory":                         "EditStory",
	"exportChatInviteLink":              "ExportChatInviteLink",
	"forwardMessage":                    "ForwardMessage",
	"forwardMessages":                   "ForwardMessages",
	"getAvailableGifts":                 "GetAvailableGifts",
	"getBusinessAccountGifts":           "GetBusinessAccountGifts",
	"getBusinessAccountStarBalance":     "GetBusinessAccountStarBalance",
	"getBusinessConnection":             "GetBusinessConnection",
	"getChat":                           "GetChat",
	"getChatAdministrators":             "GetChatAdministrators",
	"getChatGifts":                      "GetChatGifts",
	"getChatMember":                     "GetChatMember",
	"getChatMemberCount":                "GetChatMemberCount",
	"getChatMenuButton":                 "GetChatMenuButton",
	"getChatShareThemeBackdrops":        "GetChatShareThemeBackdrops",
	"getCustomEmojiStickers":            "GetCustomEmojiStickers",
	"getFile":                           "GetFile",
	"getForumTopicIconStickers":         "GetForumTopicIconStickers",
	"getGameHighScores":                 "GetGameHighScores",
	"getMe":                             "GetMe",
	"getMyDefaultAdministratorRights":   "GetMyDefaultAdministratorRights",
	"getMyStarBalance":                  "GetMyStarBalance",
	"getStarTransactions":               "GetStarTransactions",
	"getStickerSet":                     "GetStickerSet",
	"getUpdates":                        "GetUpdates",
	"getUserGifts":                      "GetUserGifts",
	"getUserProfileAudios":              "GetUserProfileAudios",
	"getUserProfilePhotos":              "GetUserProfilePhotos",
	"getWebhookInfo":                    "GetWebhookInfo",
	"hideGeneralForumTopic":             "HideGeneralForumTopic",
	"leaveChat":                         "LeaveChat",
	"pinChatMessage":                    "PinChatMessage",
	"postStory":                         "PostStory",
	"promoteChatMember":                 "PromoteChatMember",
	"readBusinessMessage":               "ReadBusinessMessage",
	"removeBusinessAccountProfilePhoto": "RemoveBusinessAccountProfilePhoto",
	"reopenForumTopic":                  "ReopenForumTopic",
	"reopenGeneralForumTopic":           "ReopenGeneralForumTopic",
	"replaceStickerInSet":               "ReplaceStickerInSet",
	"restrictChatMember":                "RestrictChatMember",
	"revokeChatInviteLink":              "RevokeChatInviteLink",
	"savePreparedInlineMessage":         "SavePreparedInlineMessage",
	"savePreparedKeyboardButton":        "SavePreparedKeyboardButton",
	"sendAnimation":                     "SendAnimation",
	"sendAudio":                         "SendAudio",
	"sendChatAction":                    "SendChatAction",
	"sendChecklist":                     "SendChecklist",
	"sendContact":                       "SendContact",
	"sendDice":                          "SendDice",
	"sendDocument":                      "SendDocument",
	"sendGame":                          "SendGame",
	"sendInvoice":                       "SendInvoice",
	"sendLocation":                      "SendLocation",
	"sendMediaGroup":                    "SendMediaGroup",
	"sendMessage":                       "SendMessage",
	"sendMessageDraft":                  "SendMessageDraft",
	"sendPaidMedia":                     "SendPaidMedia",
	"sendPhoto":                         "SendPhoto",
	"sendPoll":                          "SendPoll",
	"sendRichMessage":                   "SendRichMessage",
	"sendSticker":                       "SendSticker",
	"sendVenue":                         "SendVenue",
	"sendVideo":                         "SendVideo",
	"sendVideoNote":                     "SendVideoNote",
	"sendVoice":                         "SendVoice",
	"setBusinessAccountBio":             "SetBusinessAccountBio",
	"setBusinessAccountName":            "SetBusinessAccountName",
	"setBusinessAccountProfilePhoto":    "SetBusinessAccountProfilePhoto",
	"setBusinessAccountUsername":        "SetBusinessAccountUsername",
	"setChatAdministratorCustomTitle":   "SetChatAdministratorCustomTitle",
	"setChatDescription":                "SetChatDescription",
	"setChatMenuButton":                 "SetChatMenuButton",
	"setChatPermissions":                "SetChatPermissions",
	"setChatPhoto":                      "SetChatPhoto",
	"setChatTitle":                      "SetChatTitle",
	"setGameScore":                      "SetGameScore",
	"setMessageReaction":                "SetMessageReaction",
	"setMyDefaultAdministratorRights":   "SetMyDefaultAdministratorRights",
	"setStickerEmojiList":               "SetStickerEmojiList",
	"setStickerKeywords":                "SetStickerKeywords",
	"setStickerPositionInSet":           "SetStickerPositionInSet",
	"setStickerSetThumbnail":            "SetStickerSetThumbnail",
	"setStickerSetTitle":                "SetStickerSetTitle",
	"setUserEmojiStatus":                "SetUserEmojiStatus",
	"setWebhook":                        "SetWebhook",
	"stopMessageLiveLocation":           "StopMessageLiveLocation",
	"stopPoll":                          "StopPoll",
	"unbanChatMember":                   "UnbanChatMember",
	"unhideGeneralForumTopic":           "UnhideGeneralForumTopic",
	"unpinAllChatMessages":              "UnpinAllChatMessages",
	"unpinAllForumTopicMessages":        "UnpinAllForumTopicMessages",
	"unpinAllGeneralForumTopicMessages": "UnpinAllGeneralForumTopicMessages",
	"unpinChatMessage":                  "UnpinChatMessage",
	"uploadStickerFile":                 "UploadStickerFile",
}

// TestIntegrationSealedMethods Проверка печати интеграционного
// тестирования: каждый метод списка должен существовать в API бота.
// Удаление или переименование метода из списка — ошибка: печать снимается
// только решением владельца после повторного интеграционного тестирования.
func TestIntegrationSealedMethods(t *testing.T) {
	var (
		apiType = reflect.TypeOf(&API{})
	)

	for apiName, goName := range integrationSealedMethods {
		if _, ok := apiType.MethodByName(goName); !ok {
			t.Errorf("метод %s (Bot API %s) отсутствует в API: печать интеграционного тестирования нарушена.", goName, apiName)
		}
	}
	t.Logf("Под печатью интеграционного тестирования: %d методов.", len(integrationSealedMethods))
}
