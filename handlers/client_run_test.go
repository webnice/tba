package handlers

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/gotd/td/proto"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgtest"
	"github.com/gotd/td/tgtest/cluster"
	"github.com/gotd/td/transport"

	"github.com/webnice/tba/v11/client"
)

// TestClientRunWithCluster Проверяет Client.Run внутри процесса Run клиента:
// ошибку неавторизованной сессии, запуск менеджера обновлений и доставку события через колбэк NewClient.
func TestClientRunWithCluster(t *testing.T) {
	const (
		botToken    = "999:run-token"
		tplFatalNew = "client.New() вернул ошибку: %v."
		tplWantAuth = "Client.Run() без авторизации не вернул ошибку NotAuthorized."
		tplFatalRun = "Run() вернул ошибку: %v."
		tplTimeout  = "Обновление клиента не доставлено за отведённое время."
	)

	var (
		c           *cluster.Cluster
		srv         *tgtest.Server
		disp        *tgtest.Dispatcher
		ctx         context.Context
		cancel      context.CancelFunc
		upDone      chan error
		session     atomic.Value
		stateReady  chan struct{}
		delivered   atomic.Int32
		opts        []client.Option
		cli         *client.API
		hnd         *Client
		runCtx      context.Context
		runCancel   context.CancelFunc
		withCluster func(*telegram.Options)
		err         error
	)

	c = cluster.NewCluster(cluster.Options{Protocol: transport.Intermediate})
	srv, disp = c.DC(2, "dc")
	ctx, cancel = context.WithCancel(context.Background())
	upDone = make(chan error, 1)
	go func() { upDone <- c.Up(ctx) }()
	t.Cleanup(func() {
		cancel()
		<-upDone
	})
	select {
	case <-c.Ready():
	case err = <-upDone:
		t.Fatalf(tplFatalRun, err)
	}
	opts = []client.Option{
		client.WithResolver(c.Resolver()),
	}
	disp.HandleFunc((&tg.AuthImportBotAuthorizationRequest{}).TypeID(), func(s *tgtest.Server, req *tgtest.Request) error {
		return s.SendResult(req, &tg.AuthAuthorization{
			User: &tg.User{ID: 555, Bot: true, FirstName: "Bot"},
		})
	})
	disp.HandleFunc((&tg.UsersGetUsersRequest{}).TypeID(), func(s *tgtest.Server, req *tgtest.Request) error {
		return s.SendVector(req, &tg.User{ID: 555, Bot: true, FirstName: "Bot"})
	})
	stateReady = make(chan struct{})
	disp.HandleFunc((&tg.UpdatesGetStateRequest{}).TypeID(), func(s *tgtest.Server, req *tgtest.Request) error {
		session.Store(req.Session)
		close(stateReady)

		return s.SendResult(req, &tg.UpdatesState{Pts: 1, Date: 100, Seq: 1})
	})
	disp.HandleFunc((&tg.UpdatesGetDifferenceRequest{}).TypeID(), func(s *tgtest.Server, req *tgtest.Request) error {
		return s.SendResult(req, &tg.UpdatesDifference{
			State: tg.UpdatesState{Pts: 1, Date: 100, Seq: 1},
		})
	})
	withCluster = func(o *telegram.Options) {
		o.PublicKeys = c.Keys()
		o.DCList = c.List()
		o.DC = 2
		o.NoUpdates = true
	}
	// Client.Run без авторизации возвращает NotAuthorized.
	if cli, err = client.New(1, "hash", append(opts, client.WithRawOptions(withCluster))...); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	hnd = NewClient(cli)
	runCtx, runCancel = context.WithCancel(t.Context())
	defer runCancel()
	err = cli.WithContext(runCtx).Run(func(ctx context.Context) error {
		var err error

		if err = hnd.Run(ctx); !errors.Is(err, Errors().NotAuthorized.Anchor()) {
			t.Error(tplWantAuth)
		}
		runCancel()

		return nil
	})
	if err != nil {
		t.Fatalf(tplFatalRun, err)
	}
	// Авторизованный Client.Run запускает менеджер обновлений и доставляет событие в Client.Handle
	// через обработчик, зарегистрированный конструктором NewClient.
	if cli, err = client.New(1, "hash", append(opts, client.WithRawOptions(withCluster))...); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	hnd = NewClient(cli)
	hnd.MessageText(func(ctx ClientContext, m *tg.Message) error {
		delivered.Add(1)
		runCancel()

		return nil
	})
	runCtx, runCancel = context.WithCancel(t.Context())
	defer runCancel()
	go func() {
		var (
			sess tgtest.Session
			ok   bool
		)

		// Ожидание запроса состояния менеджером обновлений и отправка события.
		select {
		case <-stateReady:
		case <-runCtx.Done():
			return
		}
		if sess, ok = session.Load().(tgtest.Session); ok && sess.ID != 0 {
			_ = srv.Send(runCtx, sess, proto.MessageFromServer, &tg.Updates{
				Date: 101,
				Users: []tg.UserClass{
					&tg.User{ID: 555, Bot: true, FirstName: "Bot"},
				},
				Updates: []tg.UpdateClass{
					&tg.UpdateNewMessage{
						Pts:      2,
						PtsCount: 1,
						Message: &tg.Message{
							ID:      1,
							PeerID:  &tg.PeerUser{UserID: 555},
							FromID:  &tg.PeerUser{UserID: 555},
							Message: "через кластер",
							Date:    101,
						},
					},
				},
			})
		}
	}()
	err = cli.WithContext(runCtx).Run(func(ctx context.Context) error {
		var err error

		if _, err = cli.Auth().Bot(ctx, botToken); err != nil {
			return err
		}
		// Запрос Self через users.getUsers фиксирует selfID в gotd-клиенте.
		if _, err = cli.Raw().Self(ctx); err != nil {
			return err
		}

		return hnd.Run(ctx)
	})
	if err != nil {
		t.Fatalf(tplFatalRun, err)
	}
	if delivered.Load() != 1 {
		t.Error(tplTimeout)
	}
}
