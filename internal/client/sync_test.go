// Package client provides tests for Sync methods.
package client

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/tradekmv/gophkeeper.git/internal/model"
	pbv1 "github.com/tradekmv/gophkeeper.git/proto/api/v1"
)

func TestGetSyncSuccess(t *testing.T) {
	ctrl, client, _, _, mockSync := setupMockClient(t)
	defer ctrl.Finish()

	mockSync.EXPECT().GetSync(gomock.Any(), gomock.Any()).Return(&pbv1.GetSyncResponse{
		Updated: []*pbv1.Secret{
			{Id: uuid.New().String(), Type: pbv1.SecretType_SECRET_TYPE_LOGIN, Metadata: "login1"},
			{Id: uuid.New().String(), Type: pbv1.SecretType_SECRET_TYPE_NOTE, Metadata: "note1"},
		},
		Deleted: []string{uuid.New().String(), uuid.New().String()},
	}, nil)

	resp, err := client.GetSync(context.Background(), time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("GetSync failed: %v", err)
	}
	if resp == nil {
		t.Fatal("Response should not be nil")
	}
	if len(resp.Updated) != 2 {
		t.Errorf("Updated = %d, want 2", len(resp.Updated))
	}
	if len(resp.Deleted) != 2 {
		t.Errorf("Deleted = %d, want 2", len(resp.Deleted))
	}
}

func TestGetSyncWithZeroTime(t *testing.T) {
	ctrl, client, _, _, mockSync := setupMockClient(t)
	defer ctrl.Finish()

	mockSync.EXPECT().GetSync(gomock.Any(), gomock.Any()).Return(&pbv1.GetSyncResponse{
		Updated: []*pbv1.Secret{},
	}, nil)

	resp, err := client.GetSync(context.Background(), time.Time{})
	if err != nil {
		t.Fatalf("GetSync with zero time failed: %v", err)
	}
	if resp == nil {
		t.Fatal("Response should not be nil")
	}
}

func TestGetSyncError(t *testing.T) {
	ctrl, client, _, _, mockSync := setupMockClient(t)
	defer ctrl.Finish()

	mockSync.EXPECT().GetSync(gomock.Any(), gomock.Any()).Return(nil, errors.New("server unavailable"))

	_, err := client.GetSync(context.Background(), time.Now())
	if err == nil {
		t.Error("Should return error")
	}
}

func TestGetSyncNilService(t *testing.T) {
	client := &APIClient{
		syncSvc: nil,
	}
	client.setAuthToken("test-token")

	_, err := client.GetSync(context.Background(), time.Now())
	if err == nil {
		t.Error("Should return error for nil service")
	}
}

func TestGetSyncAllSecretTypes(t *testing.T) {
	ctrl, client, _, _, mockSync := setupMockClient(t)
	defer ctrl.Finish()

	for _, protoType := range []pbv1.SecretType{
		pbv1.SecretType_SECRET_TYPE_LOGIN,
		pbv1.SecretType_SECRET_TYPE_NOTE,
		pbv1.SecretType_SECRET_TYPE_CARD,
		pbv1.SecretType_SECRET_TYPE_OTP,
		pbv1.SecretType_SECRET_TYPE_FILE,
	} {
		mockSync.EXPECT().GetSync(gomock.Any(), gomock.Any()).Return(&pbv1.GetSyncResponse{
			Updated: []*pbv1.Secret{
				{Id: uuid.New().String(), Type: protoType, Metadata: "test"},
			},
		}, nil)

		_, err := client.GetSync(context.Background(), time.Now())
		if err != nil {
			t.Errorf("GetSync(%v) failed: %v", protoType, err)
		}
	}
}

func TestGetSyncNilUpdated(t *testing.T) {
	ctrl, client, _, _, mockSync := setupMockClient(t)
	defer ctrl.Finish()

	mockSync.EXPECT().GetSync(gomock.Any(), gomock.Any()).Return(&pbv1.GetSyncResponse{
		Updated: nil,
		Deleted: []string{},
	}, nil)

	resp, err := client.GetSync(context.Background(), time.Now())
	if err != nil {
		t.Fatalf("GetSync nil updated failed: %v", err)
	}
	if resp == nil {
		t.Fatal("Response should not be nil")
	}
}

func TestPostSyncSuccess(t *testing.T) {
	ctrl, client, _, _, mockSync := setupMockClient(t)
	defer ctrl.Finish()

	mockSync.EXPECT().PostSync(gomock.Any(), gomock.Any()).Return(&pbv1.PostSyncResponse{
		Synced: 2,
	}, nil)

	req := model.SyncRequest{
		Secrets: []model.SyncSecret{
			{ClientID: "c1", Type: model.TypeLogin, Metadata: "m1", Data: "d1"},
			{ClientID: "c2", Type: model.TypeNote, Metadata: "m2", Data: "d2"},
		},
	}

	resp, err := client.PostSync(context.Background(), req)
	if err != nil {
		t.Fatalf("PostSync failed: %v", err)
	}
	if resp == nil {
		t.Fatal("Response should not be nil")
	}
	if resp.Synced != 2 {
		t.Errorf("Synced = %d, want 2", resp.Synced)
	}
}

func TestPostSyncAllTypes(t *testing.T) {
	ctrl, client, _, _, mockSync := setupMockClient(t)
	defer ctrl.Finish()

	types := []model.SecretType{model.TypeLogin, model.TypeNote, model.TypeCard, model.TypeOTP, model.TypeFile}

	for _, typ := range types {
		mockSync.EXPECT().PostSync(gomock.Any(), gomock.Any()).Return(&pbv1.PostSyncResponse{
			Synced: 1,
		}, nil)

		req := model.SyncRequest{
			Secrets: []model.SyncSecret{
				{ClientID: "c1", Type: typ, Metadata: "m1", Data: "d1"},
			},
		}

		_, err := client.PostSync(context.Background(), req)
		if err != nil {
			t.Errorf("PostSync(%v) failed: %v", typ, err)
		}
	}
}

func TestPostSyncEmpty(t *testing.T) {
	ctrl, client, _, _, mockSync := setupMockClient(t)
	defer ctrl.Finish()

	mockSync.EXPECT().PostSync(gomock.Any(), gomock.Any()).Return(&pbv1.PostSyncResponse{
		Synced: 0,
	}, nil)

	resp, err := client.PostSync(context.Background(), model.SyncRequest{})
	if err != nil {
		t.Fatalf("PostSync empty failed: %v", err)
	}
	if resp == nil {
		t.Fatal("Response should not be nil")
	}
	if resp.Synced != 0 {
		t.Errorf("Synced = %d, want 0", resp.Synced)
	}
}

func TestPostSyncError(t *testing.T) {
	ctrl, client, _, _, mockSync := setupMockClient(t)
	defer ctrl.Finish()

	mockSync.EXPECT().PostSync(gomock.Any(), gomock.Any()).Return(nil, errors.New("sync failed"))

	_, err := client.PostSync(context.Background(), model.SyncRequest{})
	if err == nil {
		t.Error("Should return error")
	}
}

func TestPostSyncNilService(t *testing.T) {
	client := &APIClient{
		syncSvc: nil,
	}
	client.setAuthToken("test-token")

	_, err := client.PostSync(context.Background(), model.SyncRequest{})
	if err == nil {
		t.Error("Should return error for nil service")
	}
}

func TestPostSyncLargeBatch(t *testing.T) {
	ctrl, client, _, _, mockSync := setupMockClient(t)
	defer ctrl.Finish()

	mockSync.EXPECT().PostSync(gomock.Any(), gomock.Any()).Return(&pbv1.PostSyncResponse{
		Synced: 100,
	}, nil)

	var secrets []model.SyncSecret
	for i := 0; i < 100; i++ {
		secrets = append(secrets, model.SyncSecret{
			ClientID: uuid.New().String(),
			Type:     model.TypeNote,
			Metadata: "note-" + string(rune('a'+i%26)),
			Data:     "content",
		})
	}

	req := model.SyncRequest{Secrets: secrets}
	resp, err := client.PostSync(context.Background(), req)
	if err != nil {
		t.Fatalf("PostSync large batch failed: %v", err)
	}
	if resp == nil {
		t.Fatal("Response should not be nil")
	}
	if resp.Synced != 100 {
		t.Errorf("Synced = %d, want 100", resp.Synced)
	}
}

func TestSyncServiceClientMockMethods(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mock := NewMockSyncServiceClient(ctrl)

	mock.EXPECT().GetSync(gomock.Any(), gomock.Any()).Return(&pbv1.GetSyncResponse{}, nil)
	resp, err := mock.GetSync(context.Background(), &pbv1.GetSyncRequest{})
	if err != nil {
		t.Errorf("GetSync mock failed: %v", err)
	}
	if resp == nil {
		t.Error("GetSync response should not be nil")
	}

	mock.EXPECT().PostSync(gomock.Any(), gomock.Any()).Return(&pbv1.PostSyncResponse{Synced: 5}, nil)
	resp2, err := mock.PostSync(context.Background(), &pbv1.PostSyncRequest{})
	if err != nil {
		t.Errorf("PostSync mock failed: %v", err)
	}
	if resp2 == nil {
		t.Error("PostSync response should not be nil")
	}
	if resp2.Synced != 5 {
		t.Errorf("Synced = %d, want 5", resp2.Synced)
	}
}

func TestSyncRequestJSON(t *testing.T) {
	req := model.SyncRequest{
		Secrets: []model.SyncSecret{
			{ClientID: "c1", Type: model.TypeLogin, Metadata: "m1", Data: "d1"},
		},
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var parsed model.SyncRequest
	err = json.Unmarshal(data, &parsed)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if len(parsed.Secrets) != 1 {
		t.Errorf("Secrets = %d, want 1", len(parsed.Secrets))
	}
}

func TestSyncResultJSON(t *testing.T) {
	result := model.SyncResult{
		Synced: 10,
		SyncAt: time.Now(),
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var parsed model.SyncResult
	err = json.Unmarshal(data, &parsed)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if parsed.Synced != 10 {
		t.Errorf("Synced = %d, want 10", parsed.Synced)
	}
}

func TestPostSyncSyncedValues(t *testing.T) {
	ctrl, client, _, _, mockSync := setupMockClient(t)
	defer ctrl.Finish()

	testCases := []int{0, 1, 5, 100, 1000}

	for _, synced := range testCases {
		mockSync.EXPECT().PostSync(gomock.Any(), gomock.Any()).Return(&pbv1.PostSyncResponse{
			Synced: int32(synced),
		}, nil)

		resp, err := client.PostSync(context.Background(), model.SyncRequest{
			Secrets: []model.SyncSecret{{ClientID: "c1"}},
		})
		if err != nil {
			t.Errorf("PostSync synced=%d failed: %v", synced, err)
		}
		if resp.Synced != synced {
			t.Errorf("Synced = %d, want %d", resp.Synced, synced)
		}
	}
}
