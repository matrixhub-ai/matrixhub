// Copyright The MatrixHub Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package preset_test

import (
	"context"
	"errors"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/matrixhub-ai/matrixhub/internal/domain/git"
	gitmocks "github.com/matrixhub-ai/matrixhub/internal/domain/git/mocks"
	"github.com/matrixhub-ai/matrixhub/internal/domain/model"
	modelmocks "github.com/matrixhub-ai/matrixhub/internal/domain/model/mocks"
	"github.com/matrixhub-ai/matrixhub/internal/domain/preset"
	presetmocks "github.com/matrixhub-ai/matrixhub/internal/domain/preset/mocks"
	"github.com/matrixhub-ai/matrixhub/internal/domain/project"
	projectmocks "github.com/matrixhub-ai/matrixhub/internal/domain/project/mocks"
	"github.com/matrixhub-ai/matrixhub/internal/domain/syncjob"
)

func TestApplyIsBestEffort(t *testing.T) {
	for _, test := range []struct {
		name    string
		enabled bool
		applied bool
		err     error
	}{
		{name: "disabled"},
		{name: "seeded", enabled: true, applied: true},
		{name: "existing instance", enabled: true},
		{name: "database failure", enabled: true, err: errors.New("database unavailable")},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := presetmocks.NewMockIPresetRepo(ctrl)
			manifest := preset.DefaultManifest()
			if test.enabled {
				repo.EXPECT().SeedIfEmpty(gomock.Any(), manifest).Return(test.applied, test.err)
			}
			service := preset.NewService(test.enabled, manifest, repo, nil, nil, nil)
			require.NotPanics(t, func() { service.Apply(context.Background()) })
		})
	}
}

func TestReconcileDisabled(t *testing.T) {
	service := preset.NewService(false, preset.DefaultManifest(), nil, nil, nil, nil)
	require.NotPanics(t, func() { service.Reconcile(context.Background()) })
}

func TestReconcileRepairsOnlyExistingProxyModelsWithoutRemoteAccess(t *testing.T) {
	now := time.Now()
	for _, test := range []struct {
		name        string
		mod         model.Model
		deleted     bool
		local       bool
		repoExists  bool
		createError error
	}{
		{name: "deleted record", deleted: true},
		{name: "local project", local: true},
		{name: "missing repository"},
		{name: "existing repository", repoExists: true},
		{name: "synchronized model still repairs repository", mod: model.Model{SyncedAt: &now}},
		{name: "README is unchanged", mod: model.Model{ReadmeContent: "custom"}},
		{name: "size is unchanged", mod: model.Model{Size: 1}},
		{name: "labels are unchanged", mod: model.Model{Labels: []model.Label{{Name: "custom"}}}},
		{name: "parameter count is unchanged", mod: model.Model{ParameterCount: 1}},
		{name: "repository repair failure", createError: errors.New("disk unavailable")},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			models := modelmocks.NewMockIModelRepo(ctrl)
			projects := projectmocks.NewMockIProjectRepo(ctrl)
			git := gitmocks.NewMockIGitRepo(ctrl)
			manifest := &preset.Manifest{Models: []preset.ModelSpec{{Project: "project", Name: "model"}}}

			if test.deleted {
				models.EXPECT().GetByProjectAndName(gomock.Any(), "project", "model").
					Return(nil, errors.New("record not found"))
			} else {
				models.EXPECT().GetByProjectAndName(gomock.Any(), "project", "model").Return(&test.mod, nil)
				prj := &project.Project{}
				if !test.local {
					id := 3
					prj.RegistryID = &id
					git.EXPECT().RepositoryExists(gomock.Any(), "models", "project", "model").Return(test.repoExists, nil)
					if !test.repoExists {
						git.EXPECT().CreateRepository(gomock.Any(), "models", "project", "model").Return(test.createError)
					}
				}
				projects.EXPECT().GetProjectByName(gomock.Any(), "project").Return(prj, nil)
			}
			service := preset.NewService(true, manifest, nil, projects, models, git)
			service.Reconcile(context.Background())
		})
	}
}

func TestReconcileRetriesMissingRepositoryOnNextStartup(t *testing.T) {
	ctrl := gomock.NewController(t)
	models := modelmocks.NewMockIModelRepo(ctrl)
	projects := projectmocks.NewMockIProjectRepo(ctrl)
	git := gitmocks.NewMockIGitRepo(ctrl)
	registryID := 3
	manifest := &preset.Manifest{Models: []preset.ModelSpec{{Project: "project", Name: "model"}}}
	models.EXPECT().GetByProjectAndName(gomock.Any(), "project", "model").Return(&model.Model{}, nil).Times(3)
	projects.EXPECT().GetProjectByName(gomock.Any(), "project").
		Return(&project.Project{RegistryID: &registryID}, nil).Times(3)
	gomock.InOrder(
		git.EXPECT().RepositoryExists(gomock.Any(), "models", "project", "model").Return(false, nil),
		git.EXPECT().CreateRepository(gomock.Any(), "models", "project", "model").Return(errors.New("disk unavailable")),
		git.EXPECT().RepositoryExists(gomock.Any(), "models", "project", "model").Return(false, nil),
		git.EXPECT().CreateRepository(gomock.Any(), "models", "project", "model").Return(nil),
		git.EXPECT().RepositoryExists(gomock.Any(), "models", "project", "model").Return(true, nil),
	)
	for range 3 {
		service := preset.NewService(true, manifest, nil, projects, models, git)
		service.Reconcile(context.Background())
	}
}

func TestReconcileConcurrencyAndCancellation(t *testing.T) {
	ctrl := gomock.NewController(t)
	models := modelmocks.NewMockIModelRepo(ctrl)
	projects := projectmocks.NewMockIProjectRepo(ctrl)
	git := gitmocks.NewMockIGitRepo(ctrl)
	manifest := &preset.Manifest{}
	for i := range 4 {
		manifest.Models = append(manifest.Models, preset.ModelSpec{Project: "project", Name: strconv.Itoa(i)})
	}
	registryID := 3
	models.EXPECT().GetByProjectAndName(gomock.Any(), "project", gomock.Any()).Return(&model.Model{}, nil).Times(2)
	projects.EXPECT().GetProjectByName(gomock.Any(), "project").
		Return(&project.Project{RegistryID: &registryID}, nil).Times(2)
	git.EXPECT().RepositoryExists(gomock.Any(), "models", "project", gomock.Any()).Return(false, nil).Times(2)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var active atomic.Int32
	git.EXPECT().CreateRepository(gomock.Any(), "models", "project", gomock.Any()).
		DoAndReturn(func(ctx context.Context, _, _, _ string) error {
			active.Add(1)
			<-ctx.Done()
			return ctx.Err()
		}).Times(2)

	service := preset.NewService(true, manifest, nil, projects, models, git)
	done := make(chan struct{})
	go func() {
		defer close(done)
		service.Reconcile(ctx)
	}()
	require.Eventually(t, func() bool { return active.Load() == 2 }, time.Second, time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("reconciliation did not stop after cancellation")
	}
}

// cancelOnErrContext cancels itself when a caller checks Err, so cancellation
// lands deterministically between handing a job to a worker and the worker's
// cancellation check.
type cancelOnErrContext struct {
	context.Context
	cancel context.CancelFunc
}

func (c cancelOnErrContext) Err() error {
	c.cancel()
	return c.Context.Err()
}

func TestReconcileDropsJobsReceivedAfterCancellation(t *testing.T) {
	ctrl := gomock.NewController(t)
	// No expectations: a job received after cancellation must not reach any repository.
	models := modelmocks.NewMockIModelRepo(ctrl)
	projects := projectmocks.NewMockIProjectRepo(ctrl)
	git := gitmocks.NewMockIGitRepo(ctrl)
	manifest := &preset.Manifest{}
	for i := range 4 {
		manifest.Models = append(manifest.Models, preset.ModelSpec{Project: "project", Name: strconv.Itoa(i)})
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	service := preset.NewService(true, manifest, nil, projects, models, git)
	done := make(chan struct{})
	go func() {
		defer close(done)
		service.Reconcile(cancelOnErrContext{Context: ctx, cancel: cancel})
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		require.FailNow(t, "reconciliation did not stop after cancellation")
	}
	require.ErrorIs(t, ctx.Err(), context.Canceled)
}

func TestPendingDownloadDistinguishesPresetFromPulledFiles(t *testing.T) {
	ctx := context.Background()
	manifest := preset.DefaultManifest()
	spec := manifest.Models[0]
	initial := &model.Model{ProjectName: spec.Project, Name: spec.Name, Size: spec.Size, DefaultBranch: "main"}
	for _, tc := range []struct {
		name       string
		job        syncjob.SyncJobStatus
		files      []*git.TreeEntry
		wantNotice bool
	}{
		{name: "initial repository", files: []*git.TreeEntry{{Name: ".gitattributes"}}, wantNotice: true},
		{name: "previously pulled without a README or sync timestamp", files: []*git.TreeEntry{{Name: "weights.bin"}}},
		{name: "cache job pending", job: syncjob.SyncJobStatusPending, wantNotice: true},
		{name: "cache job failed", job: syncjob.SyncJobStatusFailed, wantNotice: true},
		{name: "cache job succeeded", job: syncjob.SyncJobStatusSucceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			jobs := presetmocks.NewMockIPresetRepo(ctrl)
			projects := projectmocks.NewMockIProjectRepo(ctrl)
			repos := gitmocks.NewMockIGitRepo(ctrl)
			registryID := 1
			projects.EXPECT().GetProjectByName(ctx, spec.Project).Return(&project.Project{RegistryID: &registryID}, nil)
			jobs.EXPECT().LatestCacheJobStatus(ctx, spec.Project, spec.Name, initial.CreatedAt).Return(tc.job, nil)
			if tc.job == syncjob.SyncJobStatusUnspecified || tc.job == syncjob.SyncJobStatusFailed {
				repos.EXPECT().RepositoryExists(ctx, "models", spec.Project, spec.Name).Return(tc.files != nil, nil)
				if tc.files != nil {
					repos.EXPECT().GetTree(ctx, "models", spec.Project, spec.Name, "main", "").Return(tc.files, nil)
				}
			}
			got, err := preset.NewService(true, manifest, jobs, projects, nil, repos).PendingDownload(ctx, initial)
			require.NoError(t, err)
			if tc.wantNotice {
				require.NotNil(t, got)
				require.Equal(t, tc.job, *got)
			} else {
				require.Nil(t, got)
			}
		})
	}

	now := time.Now()
	for _, m := range []*model.Model{
		{ProjectName: spec.Project, Name: spec.Name, Size: spec.Size, SyncedAt: &now},
		{ProjectName: spec.Project, Name: "user-model", Size: spec.Size, IsPopular: true},
		{ProjectName: spec.Project, Name: spec.Name},
	} {
		got, err := preset.NewService(true, manifest, nil, nil, nil, nil).PendingDownload(ctx, m)
		require.NoError(t, err)
		require.Nil(t, got)
	}
}
