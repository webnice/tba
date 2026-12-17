package client

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
	"github.com/gotd/td/tgtest"
)

// TestAuthUserCallbacks Проверяет методы authUser: телефон, код, пароль, отказ от регистрации.
func TestAuthUserCallbacks(t *testing.T) {
	const (
		phone       = "+79000000000"
		code        = "12345"
		pass        = "secret"
		errCode     = "сбой получения кода"
		tplWrong    = "%s(): ожидалось %q, получено %q."
		tplWantSign = "Ожидалась ошибка SignUpRequired."
		tplCodeErr  = "Code() не вернул ошибку колбэка."
	)

	var (
		u       authUser
		got     string
		tos     tg.HelpTermsOfService
		signErr *auth.SignUpRequired
		err     error
	)

	u = authUser{
		phone: phone,
		code: func(ctx context.Context, sent *tg.AuthSentCode) (string, error) {
			return code, nil
		},
		password: func(ctx context.Context) (string, error) {
			return pass, nil
		},
	}
	if got, err = u.Phone(t.Context()); err != nil || got != phone {
		t.Errorf(tplWrong, "Phone", phone, got)
	}
	if got, err = u.Code(t.Context(), &tg.AuthSentCode{}); err != nil || got != code {
		t.Errorf(tplWrong, "Code", code, got)
	}
	if got, err = u.Password(t.Context()); err != nil || got != pass {
		t.Errorf(tplWrong, "Password", pass, got)
	}
	// Пароль без колбэка возвращает пустую строку.
	u.password = nil
	if got, err = u.Password(t.Context()); err != nil || got != "" {
		t.Errorf(tplWrong, "Password(nil)", "", got)
	}
	// Ошибка колбэка кода пробрасывается.
	u.code = func(ctx context.Context, sent *tg.AuthSentCode) (string, error) {
		return "", errors.New(errCode)
	}
	if _, err = u.Code(t.Context(), &tg.AuthSentCode{}); err == nil {
		t.Error(tplCodeErr)
	}
	// Регистрация новых пользователей не поддерживается.
	tos = tg.HelpTermsOfService{}
	if err = u.AcceptTermsOfService(t.Context(), tos); !errors.As(err, &signErr) {
		t.Error(tplWantSign)
	}
	if _, err = u.SignUp(t.Context()); !errors.As(err, &signErr) {
		t.Error(tplWantSign)
	}
}

// TestAuthOutsideRun Проверяет ошибки Auth().IfNecessary и Auth().Bot вне процесса Run.
func TestAuthOutsideRun(t *testing.T) {
	const (
		tplFatal   = "New() вернул ошибку: %v."
		tplWantErr = "%s() вне Run не вернул ошибку Runtime."
	)

	var (
		api *API
		err error
	)

	if api, err = New(1, "hash"); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if err = api.Auth().IfNecessary(t.Context(), "+1", nil, nil); !errors.Is(err, Errors().Runtime.Anchor()) {
		t.Errorf(tplWantErr, "IfNecessary")
	}
	if _, err = api.Auth().Bot(t.Context(), "123:abc"); !errors.Is(err, Errors().Runtime.Anchor()) {
		t.Errorf(tplWantErr, "Bot")
	}
}

// TestAuthFlowWithCluster Проверяет полный цикл авторизации пользователя и бота против локального MTProto-сервера tgtest.
func TestAuthFlowWithCluster(t *testing.T) {
	const (
		phone       = "+79000000000"
		code        = "77777"
		botToken    = "12345:test-token"
		errCreds    = "неверный телефон или код"
		errToken    = "неверный токен бота"
		tplFatalNew = "New() вернул ошибку: %v."
		tplFatalRun = "Run() вернул ошибку: %v."
		tplCodeAsk  = "Колбэк кода вызван %d раз, ожидался 1."
		tplBotID    = "ID бота: ожидалось 555, получено %v."
		tplNilAPI   = "Raw() или API() внутри Run вернули nil."
	)

	var (
		codeCalls int
		current   atomic.Pointer[tg.User]
		tc        *testCluster
		disp      *tgtest.Dispatcher
		api       *API
		botAPI    *API
		ctx       context.Context
		cancel    context.CancelFunc
		botCtx    context.Context
		botCancel context.CancelFunc
		err       error
	)

	tc = startTestCluster(t)
	disp = tc.disp
	// Имитация users.getUsers: 401 до авторизации и объект пользователя после неё.
	disp.HandleFunc((&tg.UsersGetUsersRequest{}).TypeID(), func(s *tgtest.Server, req *tgtest.Request) error {
		var u *tg.User

		if u = current.Load(); u == nil {
			return s.SendErr(req, tgerr.New(401, "USER_NOT_AUTHORIZED"))
		}

		return s.SendVector(req, u)
	})
	// Имитация auth.sendCode и auth.signIn для пользователя.
	disp.HandleFunc((&tg.AuthSendCodeRequest{}).TypeID(), func(s *tgtest.Server, req *tgtest.Request) error {
		var (
			r   tg.AuthSendCodeRequest
			err error
		)

		if err = r.Decode(req.Buf); err != nil {
			return err
		}

		return s.SendResult(req, &tg.AuthSentCode{
			Type:          &tg.AuthSentCodeTypeApp{},
			PhoneCodeHash: "hash-1",
		})
	})
	disp.HandleFunc((&tg.AuthSignInRequest{}).TypeID(), func(s *tgtest.Server, req *tgtest.Request) error {
		var (
			r   tg.AuthSignInRequest
			u   *tg.User
			err error
		)

		if err = r.Decode(req.Buf); err != nil {
			return err
		}
		if r.PhoneNumber != phone || r.PhoneCode != code {
			return errors.New(errCreds)
		}
		u = &tg.User{ID: 777, Phone: phone, FirstName: "Tester"}
		current.Store(u)

		return s.SendResult(req, &tg.AuthAuthorization{User: u})
	})
	// Имитация auth.importBotAuthorization для бота.
	disp.HandleFunc((&tg.AuthImportBotAuthorizationRequest{}).TypeID(), func(s *tgtest.Server, req *tgtest.Request) error {
		var (
			r   tg.AuthImportBotAuthorizationRequest
			u   *tg.User
			err error
		)

		if err = r.Decode(req.Buf); err != nil {
			return err
		}
		if r.BotAuthToken != botToken {
			return errors.New(errToken)
		}
		u = &tg.User{ID: 555, Bot: true, FirstName: "Bot"}
		current.Store(u)

		return s.SendResult(req, &tg.AuthAuthorization{User: u})
	})
	// Авторизация пользователя по телефону и коду.
	if api, err = New(1, "hash", tc.opts...); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	ctx, cancel = context.WithCancel(t.Context())
	defer cancel()
	err = api.WithContext(ctx).Run(func(ctx context.Context) error {
		var err error

		if api.Raw() == nil || api.API() == nil {
			t.Fatal(tplNilAPI)
		}
		if err = api.Auth().IfNecessary(ctx, phone, func(ctx context.Context, sent *tg.AuthSentCode) (string, error) {
			codeCalls++

			return code, nil
		}, nil); err != nil {
			return err
		}
		// Повторный вызов при активной сессии не запрашивает код повторно.
		if err = api.Auth().IfNecessary(ctx, phone, func(ctx context.Context, sent *tg.AuthSentCode) (string, error) {
			codeCalls++

			return code, nil
		}, nil); err != nil {
			return err
		}
		cancel()

		return nil
	})
	if err != nil {
		t.Fatalf(tplFatalRun, err)
	}
	if codeCalls != 1 {
		t.Errorf(tplCodeAsk, codeCalls)
	}
	// Авторизация ботом по токену (новый клиент с чистой сессией).
	if botAPI, err = New(1, "hash", tc.opts...); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	botCtx, botCancel = context.WithCancel(t.Context())
	defer botCancel()
	err = botAPI.WithContext(botCtx).Run(func(ctx context.Context) error {
		var (
			authRes *tg.AuthAuthorization
			botUser *tg.User
			ok      bool
			err     error
		)

		if authRes, err = botAPI.Auth().Bot(ctx, botToken); err != nil {
			return err
		}
		if botUser, ok = authRes.User.(*tg.User); !ok || botUser.ID != 555 {
			t.Errorf(tplBotID, authRes.User)
		}
		botCancel()

		return nil
	})
	if err != nil {
		t.Fatalf(tplFatalRun, err)
	}
}
