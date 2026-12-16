package types

// Sticker Этот объект представляет стикер.
type Sticker struct {
	// FileID Идентификатор этого файла, который можно использовать для скачивания или повторного использования файла.
	FileID string `json:"file_id"`
	// FileUniqueID Уникальный идентификатор этого файла, который должен оставаться одинаковым со временем и для разных ботов. Нельзя использовать для загрузки.
	FileUniqueID string `json:"file_unique_id"`
	// Type Тип стикера, в настоящее время один из “regular”, “mask”, “custom_emoji”. Тип стикера не зависит от его формата, который определяется полями.
	Type string `json:"type"`
	// Width Ширина стикера.
	Width int32 `json:"width"`
	// Height Высота стикера.
	Height int32 `json:"height"`
	// IsAnimated Истина, если стикер анимированный.
	IsAnimated bool `json:"is_animated"`
	// IsVideo Истина, если стикер является видео-стикером.
	IsVideo bool `json:"is_video"`
	// Thumbnail Миниатюра стикера в формате .WEBP или .JPG.
	Thumbnail *PhotoSize `json:"thumbnail,omitempty"`
	// Emoji Эмодзи, связанный со стикером.
	Emoji string `json:"emoji,omitempty"`
	// SetName Имя стикерсета, к которому принадлежит стикер.
	SetName string `json:"set_name,omitempty"`
	// PremiumAnimation Для премиальных обычных стикеров — премиальная анимация стикера.
	PremiumAnimation File `json:"premium_animation,omitempty"`
	// MaskPosition Для масок-стикеров — позиция, где следует разместить маску.
	MaskPosition *MaskPosition `json:"mask_position,omitempty"`
	// CustomEmojiID Для кастомных эмодзи-стикеров — уникальный идентификатор кастомного эмодзи.
	CustomEmojiID string `json:"custom_emoji_id,omitempty"`
	// NeedsRepainting Истина, если стикер должен перекрашиваться в цвет текста в сообщениях, цвет значка Telegram Premium в статусе эмодзи, белый цвет на фото.
	NeedsRepainting bool `json:"needs_repainting,omitempty"`
	// FileSize Размер файла в байтах.
	FileSize int64 `json:"file_size,omitempty"`
}

// StickerSet Этот объект представляет набор стикеров.
type StickerSet struct {
	// Name Название набора стикеров.
	Name string `json:"name"`
	// Title Название набора стикеров.
	Title string `json:"title"`
	// StickerType Тип стикеров в наборе, в настоящее время один из “regular”, “mask”, “custom_emoji”.
	StickerType string `json:"sticker_type"`
	// Stickers Список всех установленных стикеров.
	Stickers []Sticker `json:"stickers"`
	// Thumbnail Миниатюра набора стикеров в формате .WEBP, .TGS или .WEBM.
	Thumbnail *PhotoSize `json:"thumbnail,omitempty"`
}

// MaskPosition Этот объект описывает положение на лице, где по умолчанию следует размещать маску.
type MaskPosition struct {
	// Point Часть лица, относительно которой нужно разместить маску. Одно из: “forehead”, “eyes”, “mouth” или “chin”.
	Point string `json:"point"`
	// XShift Сдвиг по оси X, измеряется в ширинах маски, масштабированных под размер лица, слева направо. Например, значение -1.0 поместит маску слева.
	XShift float64 `json:"x_shift"`
	// YShift Сдвиг по оси Y, измеряется в высотах маски, масштабированных под размер лица, сверху вниз. Например, 1.0 поместит маску непосредственно.
	YShift float64 `json:"y_shift"`
	// Scale Коэффициент масштабирования маски. Например, 2.0 означает двойной размер.
	Scale float64 `json:"scale"`
}

// InputSticker Этот объект описывает стикер для добавления в набор стикеров.
type InputSticker struct {
	// Sticker Добавленный стикер. Передайте file_id строкой, чтобы отправить файл, уже существующий на серверах Telegram, передайте HTTP URL строкой, чтобы.
	Sticker File `json:"sticker"`
	// Format Формат добавленного стикера; должен быть одним из: “static” для изображения .WEBP или .PNG, “animated” для анимации .TGS, “video” для видео .WEBM.
	Format string `json:"format"`
	// EmojiList Список из 1–20 эмодзи, связанных со стикером.
	EmojiList []string `json:"emoji_list"`
	// MaskPosition Позиция, где маску следует разместить на лицах. Только для стикеров “mask”.
	MaskPosition *MaskPosition `json:"mask_position,omitempty"`
	// Keywords Список из 0–20 поисковых ключевых слов для стикера общей длиной до 64 символов. Только для стикеров “regular” и “custom_emoji”.
	Keywords []string `json:"keywords,omitempty"`
}
