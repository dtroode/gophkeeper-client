package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	apiModel "github.com/dtroode/gophkeeper-api/model"
	"github.com/dtroode/gophkeeper-client/internal/model"
	"github.com/dtroode/gophkeeper-client/pkg/workerpool"
	"github.com/google/uuid"
)

// Record implements RecordsService to encrypt data and communicate with server.
type Record struct {
	encrypter     model.Encrypter
	serverManager model.ServerManager
	workerPool    *workerpool.Pool
	chunkSize     int
}

// NewRecord creates a new Record service.
func NewRecord(
	encrypter model.Encrypter,
	serverManager model.ServerManager,
	workerPool *workerpool.Pool,
	chunkSize int,
) *Record {
	return &Record{
		encrypter:     encrypter,
		serverManager: serverManager,
		workerPool:    workerPool,
		chunkSize:     chunkSize,
	}
}

// CreateLogin creates an encrypted login record.
func (r *Record) CreateLogin(ctx context.Context, params model.CreateLoginParams) error {
	data := apiModel.Login{
		Login:    params.Login,
		Password: params.Password,
		Links:    params.Links,
	}

	binary, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to encode data: %w", err)
	}

	encrypted, err := r.encrypter.Encrypt(ctx, binary)
	if err != nil {
		return fmt.Errorf("failed to encrypt data: %w", err)
	}

	job := r.workerPool.Submit(ctx, 30*time.Minute, func(ctx context.Context) (any, error) {
		meta := model.RecordMetadata{
			Name:         params.Name,
			Description:  params.Description,
			EncryptedKey: encrypted.Key,
			Alg:          encrypted.Alg,
			Type:         model.RecordTypeLogin,
			RequestID:    uuid.New().String(),
		}
		return r.serverManager.CreateRecord(ctx, meta, encrypted.Data)
	}, true)

	select {
	case res := <-job.ResCh:
		return res.Err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// CreateBinary creates an encrypted binary record using streaming encryption.
func (r *Record) CreateBinary(ctx context.Context, params model.CreateBinaryParams) error {
	job := r.workerPool.Submit(ctx, 30*time.Minute, func(ctx context.Context) (any, error) {
		return r.createBinaryJob(ctx, params)
	}, true)

	select {
	case res := <-job.ResCh:
		return res.Err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (r *Record) createBinaryJob(ctx context.Context, params model.CreateBinaryParams) (model.Record, error) {
	encrypted, err := r.encrypter.EncryptChunks(ctx, params.Data, r.chunkSize)
	if err != nil {
		return model.Record{}, fmt.Errorf("failed to encrypt data: %w", err)
	}

	meta := model.RecordMetadata{
		Name:               params.Name,
		Description:        params.Description,
		EncryptedKey:       encrypted.Key,
		Alg:                encrypted.Alg,
		EncryptedChunkSize: encrypted.EncryptedChunkSize,
		Type:               model.RecordTypeBinary,
		RequestID:          uuid.New().String(),
	}
	return r.serverManager.CreateRecordStream(ctx, meta, encrypted.EncryptedChunkSize, encrypted.Data)
}

// GetLogin returns a decrypted login record by id.
func (r *Record) GetLogin(ctx context.Context, id string) (model.LoginRecord, error) {
	data, err := r.serverManager.GetRecord(ctx, id)
	if err != nil {
		return model.LoginRecord{}, fmt.Errorf("get record failed: %w", err)
	}

	plaintext, err := r.encrypter.Decrypt(ctx, model.Encrypted{
		Data: data.EncryptedData,
		Key:  data.Metadata.EncryptedKey,
		Alg:  data.Metadata.Alg,
	})
	if err != nil {
		return model.LoginRecord{}, fmt.Errorf("decrypt failed: %w", err)
	}

	var payload apiModel.Login
	if err := json.Unmarshal(plaintext, &payload); err != nil {
		return model.LoginRecord{}, fmt.Errorf("decode payload failed: %w", err)
	}

	rec := model.LoginRecord{Metadata: data.Metadata}
	rec.Payload.Login = payload.Login
	rec.Payload.Password = payload.Password
	rec.Payload.Links = payload.Links
	return rec, nil
}

// GetBinary returns a decrypted binary record reader by id.
func (r *Record) GetBinary(ctx context.Context, id string) (model.BinaryRecord, error) {
	meta, encReader, err := r.serverManager.GetRecordStream(ctx, id)
	if err != nil {
		return model.BinaryRecord{}, fmt.Errorf("get record stream failed: %w", err)
	}

	decryptedReader, err := r.encrypter.DecryptChunks(ctx, model.EncryptedChunks{
		Data:               encReader,
		Key:                meta.EncryptedKey,
		Alg:                meta.Alg,
		EncryptedChunkSize: meta.EncryptedChunkSize,
	})
	if err != nil {
		return model.BinaryRecord{}, fmt.Errorf("failed to decrypt stream: %w", err)
	}

	return model.BinaryRecord{Metadata: meta, Data: decryptedReader}, nil
}

// ListLogins lists metadata of login records.
func (r *Record) ListLogins(ctx context.Context) ([]model.RecordMetadata, error) {
	metas, err := r.serverManager.ListRecords(ctx, model.RecordTypeLogin)
	if err != nil {
		return nil, fmt.Errorf("list logins failed: %w", err)
	}
	return metas, nil
}

// ListBinaries lists metadata of binary records.
func (r *Record) ListBinaries(ctx context.Context) ([]model.RecordMetadata, error) {
	metas, err := r.serverManager.ListRecords(ctx, model.RecordTypeBinary)
	if err != nil {
		return nil, fmt.Errorf("list binaries failed: %w", err)
	}
	return metas, nil
}

// UpdateLogin replaces an existing login record by id with new data.
func (r *Record) UpdateLogin(ctx context.Context, id string, params model.CreateLoginParams) error {
	if err := r.serverManager.DeleteRecord(ctx, id); err != nil {
		return fmt.Errorf("delete record failed: %w", err)
	}

	return r.CreateLogin(ctx, params)
}

// UpdateBinary replaces an existing binary record by id with new data.
func (r *Record) UpdateBinary(ctx context.Context, id string, params model.CreateBinaryParams) error {
	if err := r.serverManager.DeleteRecord(ctx, id); err != nil {
		return fmt.Errorf("delete record failed: %w", err)
	}

	return r.CreateBinary(ctx, params)
}

// UpdateNote replaces an existing note record by id with new data.
func (r *Record) UpdateNote(ctx context.Context, id string, params model.CreateNoteParams) error {
	if err := r.serverManager.DeleteRecord(ctx, id); err != nil {
		return fmt.Errorf("delete record failed: %w", err)
	}

	return r.CreateNote(ctx, params)
}

// UpdateCard replaces an existing card record by id with new data.
func (r *Record) UpdateCard(ctx context.Context, id string, params model.CreateCardParams) error {
	if err := r.serverManager.DeleteRecord(ctx, id); err != nil {
		return fmt.Errorf("delete record failed: %w", err)
	}

	return r.CreateCard(ctx, params)
}

// DeleteLogin deletes a login record by id.
func (r *Record) DeleteLogin(ctx context.Context, id string) error {
	return r.serverManager.DeleteRecord(ctx, id)
}

// DeleteBinary deletes a binary record by id.
func (r *Record) DeleteBinary(ctx context.Context, id string) error {
	return r.serverManager.DeleteRecord(ctx, id)
}

// CreateNote creates an encrypted note record.
func (r *Record) CreateNote(ctx context.Context, params model.CreateNoteParams) error {
	data := apiModel.Note{Text: params.Text}
	binary, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to encode data: %w", err)
	}

	encrypted, err := r.encrypter.Encrypt(ctx, binary)
	if err != nil {
		return fmt.Errorf("failed to encrypt data: %w", err)
	}

	job := r.workerPool.Submit(ctx, 30*time.Minute, func(ctx context.Context) (any, error) {
		meta := model.RecordMetadata{
			Name:         params.Name,
			Description:  params.Description,
			EncryptedKey: encrypted.Key,
			Alg:          encrypted.Alg,
			Type:         model.RecordTypeNote,
			RequestID:    uuid.New().String(),
		}
		return r.serverManager.CreateRecord(ctx, meta, encrypted.Data)
	}, true)

	select {
	case res := <-job.ResCh:
		return res.Err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// GetNote returns a decrypted note record by id.
func (r *Record) GetNote(ctx context.Context, id string) (model.NoteRecord, error) {
	data, err := r.serverManager.GetRecord(ctx, id)
	if err != nil {
		return model.NoteRecord{}, fmt.Errorf("get record failed: %w", err)
	}

	plaintext, err := r.encrypter.Decrypt(ctx, model.Encrypted{
		Data: data.EncryptedData,
		Key:  data.Metadata.EncryptedKey,
		Alg:  data.Metadata.Alg,
	})
	if err != nil {
		return model.NoteRecord{}, fmt.Errorf("decrypt failed: %w", err)
	}

	var payload apiModel.Note
	if err := json.Unmarshal(plaintext, &payload); err != nil {
		return model.NoteRecord{}, fmt.Errorf("decode payload failed: %w", err)
	}

	res := model.NoteRecord{Metadata: data.Metadata}
	res.Payload.Text = payload.Text
	return res, nil
}

// ListNotes lists metadata of note records.
func (r *Record) ListNotes(ctx context.Context) ([]model.RecordMetadata, error) {
	metas, err := r.serverManager.ListRecords(ctx, model.RecordTypeNote)
	if err != nil {
		return nil, fmt.Errorf("list notes failed: %w", err)
	}

	return metas, nil
}

// DeleteNote deletes a note record by id.
func (r *Record) DeleteNote(ctx context.Context, id string) error {
	return r.serverManager.DeleteRecord(ctx, id)
}

// CreateCard creates an encrypted card record.
func (r *Record) CreateCard(ctx context.Context, params model.CreateCardParams) error {
	data := apiModel.Card{
		CardholderName:  params.CardholderName,
		Number:          params.Number,
		Brand:           params.Brand,
		ExpirationMonth: params.ExpirationMonth,
		ExpirationYear:  params.ExpirationYear,
		SecurityCode:    params.SecurityCode,
	}

	binary, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to encode data: %w", err)
	}

	encrypted, err := r.encrypter.Encrypt(ctx, binary)
	if err != nil {
		return fmt.Errorf("failed to encrypt data: %w", err)
	}

	job := r.workerPool.Submit(ctx, 30*time.Minute, func(ctx context.Context) (any, error) {
		meta := model.RecordMetadata{
			Name:         params.Name,
			Description:  params.Description,
			EncryptedKey: encrypted.Key,
			Alg:          encrypted.Alg,
			Type:         model.RecordTypeCard,
			RequestID:    uuid.New().String(),
		}
		return r.serverManager.CreateRecord(ctx, meta, encrypted.Data)
	}, true)

	select {
	case res := <-job.ResCh:
		return res.Err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// GetCard returns a decrypted card record by id.
func (r *Record) GetCard(ctx context.Context, id string) (model.CardRecord, error) {
	data, err := r.serverManager.GetRecord(ctx, id)
	if err != nil {
		return model.CardRecord{}, fmt.Errorf("get record failed: %w", err)
	}

	plaintext, err := r.encrypter.Decrypt(ctx, model.Encrypted{
		Data: data.EncryptedData,
		Key:  data.Metadata.EncryptedKey,
		Alg:  data.Metadata.Alg,
	})
	if err != nil {
		return model.CardRecord{}, fmt.Errorf("decrypt failed: %w", err)
	}

	var payload apiModel.Card
	if err := json.Unmarshal(plaintext, &payload); err != nil {
		return model.CardRecord{}, fmt.Errorf("decode payload failed: %w", err)
	}

	res := model.CardRecord{Metadata: data.Metadata}
	res.Payload.CardholderName = payload.CardholderName
	res.Payload.Number = payload.Number
	res.Payload.Brand = payload.Brand
	res.Payload.ExpirationMonth = payload.ExpirationMonth
	res.Payload.ExpirationYear = payload.ExpirationYear
	res.Payload.SecurityCode = payload.SecurityCode
	return res, nil
}

// ListCards lists metadata of card records.
func (r *Record) ListCards(ctx context.Context) ([]model.RecordMetadata, error) {
	metas, err := r.serverManager.ListRecords(ctx, model.RecordTypeCard)
	if err != nil {
		return nil, fmt.Errorf("list cards failed: %w", err)
	}

	return metas, nil
}

// DeleteCard deletes a card record by id.
func (r *Record) DeleteCard(ctx context.Context, id string) error {
	return r.serverManager.DeleteRecord(ctx, id)
}
