package kubernetes_events

import (
	"log/slog"
	"net/url"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"

	"github.com/grafana/alloy/internal/component"
	"github.com/grafana/alloy/internal/component/common/config"
	"github.com/grafana/alloy/internal/service/cluster"
)

func TestUpdateRestartsControllers(t *testing.T) {
	tests := []struct {
		name        string
		update      func(args *Arguments)
		wantRestart bool
	}{
		{
			name:   "no change",
			update: func(*Arguments) {},
		},
		{
			name:        "job_name",
			update:      func(args *Arguments) { args.JobName = "new-job" },
			wantRestart: true,
		},
		{
			name:        "log_format",
			update:      func(args *Arguments) { args.LogFormat = logFormatJson },
			wantRestart: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := DefaultArguments
			args.Namespaces = []string{"default"}
			args.Client.APIServer = config.URL{URL: &url.URL{Scheme: "http", Host: "127.0.0.1:1"}}

			c, err := New(component.Options{
				ID:             "test",
				Logger:         slog.New(slog.DiscardHandler),
				DataPath:       t.TempDir(),
				Registerer:     prometheus.NewRegistry(),
				GetServiceData: func(string) (any, error) { return cluster.Mock(), nil },
			}, args)
			require.NoError(t, err)
			defer c.positions.Stop()
			defer c.scheduler.Stop()

			before := onlyController(t, c)
			tt.update(&args)
			require.NoError(t, c.Update(args))
			after := onlyController(t, c)

			require.Equal(t, tt.wantRestart, before != after)
			require.Equal(t, args.JobName, after.opts.JobName)
			require.Equal(t, args.LogFormat, after.opts.LogFormat)
		})
	}
}

func onlyController(t *testing.T, c *Component) *eventController {
	t.Helper()
	require.Equal(t, 1, c.scheduler.Len())
	for s := range c.scheduler.Sources() {
		return s.(*eventController)
	}
	return nil
}
