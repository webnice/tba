package client

import (
	"context"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
)

// CodeFunc Колбэк получения кода подтверждения: вызывается после отправки
// кода Telegram; возвращает код, введённый пользователем.
type CodeFunc func(ctx context.Context, sentCode *tg.AuthSentCode) (string, error)

// PasswordFunc Колбэк получения облачного пароля двухфакторной
// аутентификации; вызывается, если пароль включён.
type PasswordFunc func(ctx context.Context) (string, error)

// Auth Помощник авторизации клиента: проверка и запуск потока авторизации
// пользователя поверх текущего процесса Run.
type Auth struct {
	api *API
}

// Реализация аутентификатора пользователя по колбэкам.
type authUser struct {
	phone    string
	code     CodeFunc
	password PasswordFunc
}

// SignUpRequired Ошибка регистрации: номер не зарегистрирован в Telegram.
type SignUpRequired = auth.SignUpRequired

// IfNecessary Выполняет авторизацию, если сессия текущего процесса Run ещё
// не авторизована: отправляет код на номер phone, получает код и облачный
// пароль через колбэки. При наличии действующей сессии вызовы ничего не
// делают. Действует внутри fn процесса Run.
func (a *Auth) IfNecessary(ctx context.Context, phone string, code CodeFunc, password PasswordFunc) (err error) {
	var (
		cli  *telegram.Client
		flow auth.Flow
	)

	if cli = a.api.gotd(); cli == nil {
		err = catalog.Runtime.Bind("Auth().IfNecessary")

		return
	}
	flow = auth.NewFlow(authUser{phone: phone, code: code, password: password}, auth.SendCodeOptions{})
	err = cli.Auth().IfNecessary(ctx, flow)

	return
}

// Bot Выполняет авторизацию ботом по токену; применяется для клиентских
// сессий ботов. Действует внутри fn процесса Run.
func (a *Auth) Bot(ctx context.Context, token string) (ret *tg.AuthAuthorization, err error) {
	var (
		cli *telegram.Client
	)

	if cli = a.api.gotd(); cli == nil {
		err = catalog.Runtime.Bind("Auth().Bot")

		return
	}
	ret, err = cli.Auth().Bot(ctx, token)

	return
}

// Phone Номер телефона пользователя в международном формате.
func (u authUser) Phone(context.Context) (string, error) { return u.phone, nil }

// Password Облачный пароль двухфакторной аутентификации; пустая строка,
// если пароль отсутствует.
func (u authUser) Password(ctx context.Context) (string, error) {
	if u.password == nil {
		return "", nil
	}

	return u.password(ctx)
}

// AcceptTermsOfService Пользователь не регистрируется: возвращается
// признак необходимости регистрации.
func (u authUser) AcceptTermsOfService(ctx context.Context, tos tg.HelpTermsOfService) error {
	return &auth.SignUpRequired{TermsOfService: tos}
}

// SignUp Регистрация новых пользователей не поддерживается.
func (u authUser) SignUp(ctx context.Context) (auth.UserInfo, error) {
	return auth.UserInfo{}, &auth.SignUpRequired{}
}

// Code Код подтверждения, полученный через колбэк.
func (u authUser) Code(ctx context.Context, sentCode *tg.AuthSentCode) (string, error) {
	return u.code(ctx, sentCode)
}
