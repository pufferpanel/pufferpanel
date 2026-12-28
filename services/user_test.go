package services

import (
	"fmt"
	"testing"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/pufferpanel/pufferpanel/v3/models"
	"github.com/pufferpanel/pufferpanel/v3/utils"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var db *gorm.DB
var service *User

func TestMain(m *testing.M) {
	var err error
	db, err = gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	err = db.AutoMigrate(&models.WebauthnCredential{}, &models.User{})
	if err != nil {
		panic(err)
	}

	service = &User{
		DB: db,
	}

	m.Run()
}

func TestUser_DeletePasskey(t *testing.T) {
	key1, e := utils.ConvertToBase64String("key1")
	if e != nil {
		t.Fatal(e)
		return
	}
	key2, e := utils.ConvertToBase64String("key2")
	if e != nil {
		t.Fatal(e)
		return
	}

	resetTest := func() error {
		var err error

		err = db.Where("1 = 1").Delete(&models.WebauthnCredential{}).Error
		if err != nil {
			return err
		}

		db.Create(&models.WebauthnCredential{
			ID:         key1,
			Name:       "key1",
			UserId:     1,
			Credential: webauthn.Credential{},
		})
		if err != nil {
			return err
		}

		db.Create(&models.WebauthnCredential{
			ID:         key2,
			Name:       "key2",
			UserId:     2,
			Credential: webauthn.Credential{},
		})
		if err != nil {
			return err
		}
		return nil
	}

	type args struct {
		userId uint
		id     string
	}
	tests := []struct {
		name     string
		args     args
		wantErr  assert.ErrorAssertionFunc
		validate func(t *testing.T)
	}{
		{
			name: "DeleteForSameUserAndCorrectKey",
			args: args{
				userId: 1,
				id:     "key1",
			},
			wantErr: assert.NoError,
			validate: func(t *testing.T) {
				//the key should no longer exist
				var count int64
				err := db.Model(&models.WebauthnCredential{}).Where(&models.WebauthnCredential{
					ID:     key1,
					UserId: 1,
				}).Count(&count).Error
				if !assert.NoError(t, err) {
					return
				}
				assert.Equal(t, int64(0), count)
			},
		},
		{
			name: "DeleteForSameUserAndNoSuchKey",
			args: args{
				userId: 1,
				id:     "key5",
			},
			wantErr: assert.NoError,
			validate: func(t *testing.T) {
				//should have old key still
				var count int64
				err := db.Model(&models.WebauthnCredential{}).Where(&models.WebauthnCredential{
					UserId: 1,
				}).Count(&count).Error
				if !assert.NoError(t, err) {
					return
				}
				assert.Equal(t, int64(1), count)
			},
		},
		{
			name: "DeleteForKeyOnDifferentUser",
			args: args{
				userId: 1,
				id:     "key2",
			},
			wantErr: assert.NoError,
			validate: func(t *testing.T) {
				var count int64
				err := db.Model(&models.WebauthnCredential{}).Where(&models.WebauthnCredential{
					ID: key2,
				}).Count(&count).Error
				if !assert.NoError(t, err) {
					return
				}
				assert.Equal(t, int64(1), count)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := resetTest()
			if err != nil {
				t.Fatal(err)
				return
			}

			tt.wantErr(t, service.DeletePasskey(tt.args.userId, tt.args.id), fmt.Sprintf("DeletePasskey(%v, %v)", tt.args.userId, tt.args.id))
			tt.validate(t)
		})
	}
}
