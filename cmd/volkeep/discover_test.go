package main

import (
	"testing"

	"github.com/deadnews/volkeep/internal/dockerx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiscover_SinglePerContainer(t *testing.T) {
	t.Parallel()

	containers := []dockerx.Container{
		{
			ID:   "abc",
			Name: "rss2tg",
			Labels: map[string]string{
				"volkeep.enable":         "true",
				"volkeep.stop":           "true",
				"volkeep.retention-days": "3",
			},
			Volumes: []string{"rss2tg_data"},
		},
	}
	got, _ := discover(containers, 7)
	require.Len(t, got, 1)
	assert.Equal(t, 3, got[0].RetentionDays)
	assert.True(t, got[0].Stop)
}

func TestDiscover_MultiVolume(t *testing.T) {
	t.Parallel()

	containers := []dockerx.Container{
		{
			ID:      "abc",
			Name:    "app",
			Labels:  map[string]string{"volkeep.enable": "true"},
			Volumes: []string{"app_data", "app_cache"},
		},
	}
	got, _ := discover(containers, 7)
	require.Len(t, got, 1)
	assert.Equal(t, []string{"app_data", "app_cache"}, got[0].Volumes, "one group holds both volumes")
}

func TestDiscover_VolumesWhitelist(t *testing.T) {
	t.Parallel()

	containers := []dockerx.Container{
		{
			Name: "app",
			Labels: map[string]string{
				"volkeep.enable":  "true",
				"volkeep.volumes": "app_data",
			},
			Volumes: []string{"app_data", "app_cache"},
		},
	}
	got, _ := discover(containers, 7)
	require.Len(t, got, 1)
	assert.Equal(t, []string{"app_data"}, got[0].Volumes)
}

func TestDiscover_SharedVolume(t *testing.T) {
	t.Parallel()

	containers := []dockerx.Container{
		{
			Name:    "a",
			Labels:  map[string]string{"volkeep.enable": "true"},
			Volumes: []string{"shared"},
		},
		{
			Name:    "b",
			Labels:  map[string]string{"volkeep.enable": "true"},
			Volumes: []string{"shared", "b_data"},
		},
	}
	got, _ := discover(containers, 7)
	require.Len(t, got, 2)
	assert.Equal(t, "a", got[0].Container.Name, "first owner wins the shared volume")
	assert.Equal(t, []string{"b_data"}, got[1].Volumes, "shared volume backed up once")
}

func TestDiscover_SharedVolumeGoesToHookedContainer(t *testing.T) {
	logBuf := captureLogs(t)

	containers := []dockerx.Container{
		{
			Name:    "app",
			Labels:  map[string]string{"volkeep.enable": "true"},
			Volumes: []string{"pgdump", "app_data"},
		},
		{
			Name:    "postgres",
			Running: true,
			Labels: map[string]string{
				"volkeep.enable":   "true",
				"volkeep.volumes":  "pgdump",
				"volkeep.exec-pre": "pg_dump -f /dump/db.dump app",
			},
			Volumes: []string{"pgdata", "pgdump"},
		},
	}
	got, _ := discover(containers, 7)

	require.Len(t, got, 2)
	assert.Equal(t, "postgres", got[0].Container.Name, "the exec container wins despite list order")
	assert.Equal(t, []string{"pgdump"}, got[0].Volumes)
	assert.Equal(t, []string{"app_data"}, got[1].Volumes, "the plain container keeps the rest")
	assert.NotContains(t, logBuf.String(), "level=WARN", "no hook was lost")
}

func TestDiscover_SharedVolumeGoesToRunningHookedContainer(t *testing.T) {
	t.Parallel()

	hooks := map[string]string{
		"volkeep.enable":   "true",
		"volkeep.volumes":  "pgdump",
		"volkeep.exec-pre": "pg_dump -f /dump/db.dump app",
	}
	containers := []dockerx.Container{
		{Name: "postgres-run-1", Labels: hooks, Volumes: []string{"pgdump"}},
		{Name: "postgres", Running: true, Labels: hooks, Volumes: []string{"pgdump"}},
	}
	got, _ := discover(containers, 7)

	require.Len(t, got, 1)
	assert.Equal(t, "postgres", got[0].Container.Name,
		"the running container wins over a stopped copy listed first")
}

func TestDiscover_SharedVolumeSkipsStoppedHookedContainer(t *testing.T) {
	t.Parallel()

	containers := []dockerx.Container{
		{
			Name: "postgres",
			Labels: map[string]string{
				"volkeep.enable":   "true",
				"volkeep.volumes":  "pgdump",
				"volkeep.exec-pre": "pg_dump -f /dump/db.dump app",
			},
			Volumes: []string{"pgdump"},
		},
		{
			Name:    "app",
			Running: true,
			Labels:  map[string]string{"volkeep.enable": "true"},
			Volumes: []string{"pgdump"},
		},
	}
	got, _ := discover(containers, 7)

	require.Len(t, got, 1)
	assert.Equal(t, "app", got[0].Container.Name,
		"a plain container backs up what a stopped exec container would fail")
}

func TestDiscover_SharedVolumeLosingExecWarns(t *testing.T) {
	logBuf := captureLogs(t)

	containers := []dockerx.Container{
		{
			Name:    "app",
			Running: true,
			Labels:  map[string]string{"volkeep.enable": "true", "volkeep.stop": "true"},
			Volumes: []string{"pgdump", "app_data"},
		},
		{
			Name:    "postgres",
			Running: true,
			Labels: map[string]string{
				"volkeep.enable":   "true",
				"volkeep.volumes":  "pgdump",
				"volkeep.exec-pre": "pg_dump -f /dump/db.dump app",
			},
			Volumes: []string{"pgdata", "pgdump"},
		},
	}
	got, _ := discover(containers, 7)

	require.Len(t, got, 1)
	assert.Empty(t, got[0].Exec, "the first hooked container won the volume, so no dump runs")
	assert.Contains(t, logBuf.String(), "Shared volume claimed by another container")
	assert.Contains(t, logBuf.String(), "claimed_by=app")
}

func TestDiscover_SharedVolumeWithoutExecIsQuiet(t *testing.T) {
	logBuf := captureLogs(t)

	containers := []dockerx.Container{
		{
			Name:    "a",
			Labels:  map[string]string{"volkeep.enable": "true"},
			Volumes: []string{"shared"},
		},
		{
			Name:    "b",
			Labels:  map[string]string{"volkeep.enable": "true"},
			Volumes: []string{"shared", "b_data"},
		},
	}
	discover(containers, 7)

	assert.NotContains(t, logBuf.String(), "level=WARN", "plain sharing is the documented behaviour")
}

func TestDiscover_AllVolumesShared(t *testing.T) {
	t.Parallel()

	containers := []dockerx.Container{
		{
			Name:    "a",
			Labels:  map[string]string{"volkeep.enable": "true"},
			Volumes: []string{"shared"},
		},
		{
			Name:    "b",
			Labels:  map[string]string{"volkeep.enable": "true"},
			Volumes: []string{"shared"},
		},
	}
	got, skipped := discover(containers, 7)
	require.Len(t, got, 1, "a container left with no volumes yields no group")
	assert.Equal(t, "a", got[0].Container.Name)
	assert.Empty(t, skipped, "its volume is still backed up, so nothing was skipped")
}

func TestDiscover_MissingVolume(t *testing.T) {
	t.Parallel()

	containers := []dockerx.Container{
		{
			Name: "app",
			Labels: map[string]string{
				"volkeep.enable":  "true",
				"volkeep.volumes": "missing",
			},
			Volumes: []string{"other"},
		},
	}
	got, skipped := discover(containers, 7)
	assert.Empty(t, got, "misconfigured container is skipped, not fatal")
	assert.Equal(t, []string{"other"}, skipped)
}

func TestDiscover_Exec(t *testing.T) {
	t.Parallel()

	containers := []dockerx.Container{
		{
			Name: "db",
			Labels: map[string]string{
				"volkeep.enable":   "true",
				"volkeep.exec-pre": "pg_dump -Fc -f /dump/db.dump app",
				"volkeep.volumes":  "app_dump",
			},
			Volumes: []string{"app_data", "app_dump"},
		},
	}
	got, _ := discover(containers, 7)
	require.Len(t, got, 1)
	assert.Equal(t, []string{"app_dump"}, got[0].Volumes)
	assert.Equal(t, []string{"pg_dump", "-Fc", "-f", "/dump/db.dump", "app"}, got[0].Exec)
}

func TestDiscover_ExecWithoutVolumes(t *testing.T) {
	t.Parallel()

	containers := []dockerx.Container{
		{
			Name: "db",
			Labels: map[string]string{
				"volkeep.enable":   "true",
				"volkeep.exec-pre": "pg_dump -Fc -f /dump/db.dump app",
			},
			Volumes: []string{"app_data"},
		},
	}
	got, skipped := discover(containers, 7)
	assert.Empty(t, got, "exec without an explicit whitelist is skipped, not fatal")
	assert.Equal(t, []string{"app_data"}, skipped)
}
