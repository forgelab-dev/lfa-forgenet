package sqlite_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab-dev/lfa-forgenet/internal/store"
)

func newServiceLink(id, database, app, service string) *store.ServiceLink {
	return &store.ServiceLink{ID: id, DatabaseProjectID: database, AppProjectID: app, AppService: service, CreatedBy: "user:usr_1"}
}

func TestServiceLinks_CreateGetDelete(t *testing.T) {
	ctx := context.Background()
	links := newTestStore(t).ServiceLinks()

	l := newServiceLink("lnk_1", "pg", "boutique", "web")
	require.NoError(t, links.CreateServiceLink(ctx, l))
	assert.False(t, l.CreatedAt.IsZero(), "la date de création est fixée à l'insertion")

	got, err := links.GetServiceLink(ctx, "lnk_1")
	require.NoError(t, err)
	assert.Equal(t, "pg", got.DatabaseProjectID)
	assert.Equal(t, "boutique", got.AppProjectID)
	assert.Equal(t, "web", got.AppService)
	assert.Equal(t, "user:usr_1", got.CreatedBy)
	assert.WithinDuration(t, l.CreatedAt, got.CreatedAt, time.Microsecond)

	require.NoError(t, links.DeleteServiceLink(ctx, "lnk_1"))
	_, err = links.GetServiceLink(ctx, "lnk_1")
	assert.ErrorIs(t, err, store.ErrNotFound)
	assert.ErrorIs(t, links.DeleteServiceLink(ctx, "lnk_1"), store.ErrNotFound)
}

func TestServiceLinks_OneLinkPerServiceAndDatabase(t *testing.T) {
	ctx := context.Background()
	links := newTestStore(t).ServiceLinks()

	require.NoError(t, links.CreateServiceLink(ctx, newServiceLink("lnk_1", "pg", "boutique", "web")))
	assert.ErrorIs(t, links.CreateServiceLink(ctx, newServiceLink("lnk_2", "pg", "boutique", "web")), store.ErrConflict)
	// Un autre service de la même application, ou une autre base, restent possibles.
	require.NoError(t, links.CreateServiceLink(ctx, newServiceLink("lnk_3", "pg", "boutique", "worker")))
	require.NoError(t, links.CreateServiceLink(ctx, newServiceLink("lnk_4", "redis", "boutique", "web")))
}

func TestServiceLinks_NeverToItself(t *testing.T) {
	ctx := context.Background()
	links := newTestStore(t).ServiceLinks()

	assert.Error(t, links.CreateServiceLink(ctx, newServiceLink("lnk_1", "pg", "pg", "web")))
}

func TestServiceLinks_ListByProjectOnEitherSide(t *testing.T) {
	ctx := context.Background()
	links := newTestStore(t).ServiceLinks()

	for _, l := range []*store.ServiceLink{
		newServiceLink("lnk_1", "redis", "boutique", "web"),
		newServiceLink("lnk_2", "pg", "vitrine", "web"),
		newServiceLink("lnk_3", "pg", "boutique", "web"),
	} {
		require.NoError(t, links.CreateServiceLink(ctx, l))
	}

	ids := func(list []*store.ServiceLink) []string {
		out := make([]string, 0, len(list))
		for _, l := range list {
			out = append(out, l.ID)
		}
		return out
	}
	all, err := links.ListServiceLinks(ctx, "")
	require.NoError(t, err)
	assert.Equal(t, []string{"lnk_3", "lnk_2", "lnk_1"}, ids(all), "triées par base, application puis service")

	ofDatabase, err := links.ListServiceLinks(ctx, "pg")
	require.NoError(t, err)
	assert.Equal(t, []string{"lnk_3", "lnk_2"}, ids(ofDatabase))

	ofApp, err := links.ListServiceLinks(ctx, "boutique")
	require.NoError(t, err)
	assert.Equal(t, []string{"lnk_3", "lnk_1"}, ids(ofApp))
}
