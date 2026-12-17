package client

import (
	"context"
	"errors"
	"testing"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tgtest"
	"github.com/gotd/td/tgtest/cluster"
	"github.com/gotd/td/transport"
)

// Локальный MTProto-кластер tgtest для тестов клиента.
type testCluster struct {
	srv  *tgtest.Server
	disp *tgtest.Dispatcher
	opts []Option
}

// Запуск локального MTProto-сервера на DC 2 с автоматической остановкой в конце теста.
func startTestCluster(t *testing.T) (ret *testCluster) {
	t.Helper()

	const tplFatalCluster = "Ошибка кластера tgtest: %v."

	var (
		c      *cluster.Cluster
		srv    *tgtest.Server
		disp   *tgtest.Dispatcher
		ctx    context.Context
		cancel context.CancelFunc
		upDone chan error
		err    error
	)

	c = cluster.NewCluster(cluster.Options{Protocol: transport.Intermediate})
	srv, disp = c.DC(2, "dc")
	ctx, cancel = context.WithCancel(context.Background())
	upDone = make(chan error, 1)
	go func() { upDone <- c.Up(ctx) }()
	t.Cleanup(func() {
		var err error

		cancel()
		if err = <-upDone; err != nil && !errors.Is(err, context.Canceled) {
			t.Errorf(tplFatalCluster, err)
		}
	})
	select {
	case <-c.Ready():
	case err = <-upDone:
		t.Fatalf(tplFatalCluster, err)
	}
	ret = &testCluster{
		srv:  srv,
		disp: disp,
		opts: []Option{
			WithResolver(c.Resolver()),
			WithRawOptions(func(o *telegram.Options) {
				o.PublicKeys = c.Keys()
				o.DCList = c.List()
				o.DC = 2
				o.NoUpdates = true
			}),
		},
	}

	return
}
