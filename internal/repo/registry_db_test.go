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

package repo

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestRegistryRepo_GetRegistryByName(t *testing.T) {
	query := exactSQL("SELECT * FROM `registries` WHERE name = ? ORDER BY `registries`.`id` LIMIT ?")

	t.Run("returns the registry with that name", func(t *testing.T) {
		db, mock := newMockGormDB(t)
		mock.ExpectQuery(query).
			WithArgs("hf-mirror", 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow(7, "hf-mirror"))

		got, err := (&RegistryRepo{db: db}).GetRegistryByName(context.Background(), "hf-mirror")

		require.NoError(t, err)
		require.Equal(t, 7, got.ID)
		require.Equal(t, "hf-mirror", got.Name)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("reports an unused name as not found", func(t *testing.T) {
		db, mock := newMockGormDB(t)
		mock.ExpectQuery(query).
			WithArgs("missing", 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", "name"}))

		got, err := (&RegistryRepo{db: db}).GetRegistryByName(context.Background(), "missing")

		require.ErrorIs(t, err, gorm.ErrRecordNotFound)
		require.Nil(t, got)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
