package handlers

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/dtroode/gophkeeper-client/internal/logger"
	"github.com/dtroode/gophkeeper-client/internal/model"
)

// RecordHandler handles record-related CLI commands.
type RecordHandler struct {
	recordService model.RecordsService
	logger        *logger.Logger
}

// NewRecord creates a new RecordHandler.
func NewRecord(recordService model.RecordsService, logger *logger.Logger) *RecordHandler {
	return &RecordHandler{
		recordService: recordService,
		logger:        logger,
	}
}

func (h *RecordHandler) SaveLogin(ctx context.Context) error {
	fmt.Print("Enter name: ")
	name, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read name failed", "err", err)
		}
		return fmt.Errorf("failed to read name: %w", err)
	}

	fmt.Print("Enter description: ")
	description, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read description failed", "err", err)
		}
		return fmt.Errorf("failed to read description: %w", err)
	}

	fmt.Print("Enter login: ")
	login, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read login failed", "err", err)
		}
		return fmt.Errorf("failed to read login: %w", err)
	}

	fmt.Print("Enter password: ")
	password, err := ReadPassword()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read password failed", "err", err)
		}
		return fmt.Errorf("failed to read password: %w", err)
	}

	fmt.Print("Enter links (comma separated, optional): ")
	linksStr, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read links failed", "err", err)
		}
		return fmt.Errorf("failed to read links: %w", err)
	}

	var links []string
	if linksStr != "" {
		for _, link := range strings.Split(linksStr, ",") {
			links = append(links, strings.TrimSpace(link))
		}
	}

	if h.recordService == nil {
		if h.logger != nil {
			h.logger.Error("record service not initialized")
		}
		return fmt.Errorf("record service not initialized (P0)")
	}

	params := model.CreateLoginParams{
		Name:        name,
		Description: description,
		Login:       login,
		Password:    password,
		Links:       links,
	}

	if err := h.recordService.CreateLogin(ctx, params); err != nil {
		if h.logger != nil {
			h.logger.Error("create login failed", "err", err)
		}
		return err
	}

	output := map[string]interface{}{
		"status":  "success",
		"message": "Login saved successfully",
		"type":    "login",
	}

	return PrintJSON(output)
}

func (h *RecordHandler) GetLogin(ctx context.Context, id string) error {
	if h.recordService == nil {
		if h.logger != nil {
			h.logger.Error("record service not initialized")
		}
		return fmt.Errorf("record service not initialized (P0)")
	}

	record, err := h.recordService.GetLogin(ctx, id)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("get login failed", "err", err, "id", id)
		}
		return err
	}

	output := map[string]interface{}{
		"status": "success",
		"type":   "login",
		"data":   record,
	}

	return PrintJSON(output)
}

func (h *RecordHandler) ListLogins(ctx context.Context) error {
	if h.recordService == nil {
		if h.logger != nil {
			h.logger.Error("record service not initialized")
		}
		return fmt.Errorf("record service not initialized (P0)")
	}

	records, err := h.recordService.ListLogins(ctx)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("list logins failed", "err", err)
		}
		return err
	}

	output := map[string]interface{}{
		"status": "success",
		"type":   "login",
		"count":  len(records),
		"data":   records,
	}

	return PrintJSON(output)
}

func (h *RecordHandler) SaveBinary(ctx context.Context) error {
	fmt.Print("Enter name: ")
	name, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read name failed", "err", err)
		}
		return fmt.Errorf("failed to read name: %w", err)
	}

	fmt.Print("Enter description: ")
	description, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read description failed", "err", err)
		}
		return fmt.Errorf("failed to read description: %w", err)
	}

	fmt.Print("Enter file path: ")
	filePath, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read file path failed", "err", err)
		}
		return fmt.Errorf("failed to read file path: %w", err)
	}

	file, err := os.Open(filePath)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("open file failed", "err", err, "path", filePath)
		}
		return fmt.Errorf("failed to open file: %w", err)
	}

	if h.recordService == nil {
		file.Close()
		return fmt.Errorf("record service not initialized (P0)")
	}

	// Get file size for output without loading entire file into memory
	fileInfo, err := file.Stat()
	if err != nil {
		file.Close()
		if h.logger != nil {
			h.logger.Error("stat file failed", "err", err, "path", filePath)
		}
		return fmt.Errorf("failed to get file info: %w", err)
	}
	fileSize := fileInfo.Size()

	params := model.CreateBinaryParams{
		Name:        name,
		Description: description,
		Data:        file, // Pass file directly as io.ReadCloser
	}

	if err := h.recordService.CreateBinary(ctx, params); err != nil {
		if h.logger != nil {
			h.logger.Error("create binary failed", "err", err, "path", filePath)
		}
		return err
	}

	output := map[string]interface{}{
		"status":  "success",
		"message": "Binary file saved successfully",
		"type":    "binary",
		"size":    fileSize,
	}

	return PrintJSON(output)
}

func (h *RecordHandler) GetBinary(ctx context.Context, id string) error {
	if h.recordService == nil {
		if h.logger != nil {
			h.logger.Error("record service not initialized")
		}
		return fmt.Errorf("record service not initialized (P0)")
	}

	record, err := h.recordService.GetBinary(ctx, id)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("get binary failed", "err", err, "id", id)
		}
		return err
	}

	fmt.Print("Enter output file path: ")
	outputPath, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read output path failed", "err", err)
		}
		return fmt.Errorf("failed to read output path: %w", err)
	}

	outFile, err := os.Create(outputPath)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("create output file failed", "err", err, "path", outputPath)
		}
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	written, err := io.Copy(outFile, record.Data)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("write output file failed", "err", err, "path", outputPath)
		}
		return fmt.Errorf("failed to write file: %w", err)
	}

	output := map[string]interface{}{
		"status":   "success",
		"type":     "binary",
		"metadata": record.Metadata,
		"output":   outputPath,
		"size":     written,
	}

	return PrintJSON(output)
}

func (h *RecordHandler) ListBinaries(ctx context.Context) error {
	if h.recordService == nil {
		if h.logger != nil {
			h.logger.Error("record service not initialized")
		}
		return fmt.Errorf("record service not initialized (P0)")
	}

	records, err := h.recordService.ListBinaries(ctx)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("list binaries failed", "err", err)
		}
		return err
	}

	output := map[string]interface{}{
		"status": "success",
		"type":   "binary",
		"count":  len(records),
		"data":   records,
	}

	return PrintJSON(output)
}

func (h *RecordHandler) SaveNote(ctx context.Context) error {
	fmt.Print("Enter name: ")
	name, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read name failed", "err", err)
		}
		return fmt.Errorf("failed to read name: %w", err)
	}

	fmt.Print("Enter description: ")
	description, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read description failed", "err", err)
		}
		return fmt.Errorf("failed to read description: %w", err)
	}

	fmt.Print("Enter note text: ")
	text, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read text failed", "err", err)
		}
		return fmt.Errorf("failed to read text: %w", err)
	}

	if h.recordService == nil {
		if h.logger != nil {
			h.logger.Error("record service not initialized")
		}
		return fmt.Errorf("record service not initialized (P0)")
	}

	params := model.CreateNoteParams{
		Name:        name,
		Description: description,
		Text:        text,
	}
	if err := h.recordService.CreateNote(ctx, params); err != nil {
		if h.logger != nil {
			h.logger.Error("create note failed", "err", err)
		}
		return err
	}
	output := map[string]interface{}{
		"status":  "success",
		"message": "Note saved successfully",
		"type":    "note",
	}
	return PrintJSON(output)
}

func (h *RecordHandler) GetNote(ctx context.Context, id string) error {
	if h.recordService == nil {
		if h.logger != nil {
			h.logger.Error("record service not initialized")
		}
		return fmt.Errorf("record service not initialized (P0)")
	}
	record, err := h.recordService.GetNote(ctx, id)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("get note failed", "err", err, "id", id)
		}
		return err
	}
	output := map[string]interface{}{
		"status": "success",
		"type":   "note",
		"data":   record,
	}
	return PrintJSON(output)
}

func (h *RecordHandler) ListNotes(ctx context.Context) error {
	if h.recordService == nil {
		if h.logger != nil {
			h.logger.Error("record service not initialized")
		}
		return fmt.Errorf("record service not initialized (P0)")
	}
	records, err := h.recordService.ListNotes(ctx)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("list notes failed", "err", err)
		}
		return err
	}
	output := map[string]interface{}{
		"status": "success",
		"type":   "note",
		"count":  len(records),
		"data":   records,
	}
	return PrintJSON(output)
}

func (h *RecordHandler) SaveCard(ctx context.Context) error {
	fmt.Print("Enter name: ")
	name, err := ReadLine()
	if err != nil {
		return fmt.Errorf("failed to read name: %w", err)
	}

	fmt.Print("Enter description: ")
	description, err := ReadLine()
	if err != nil {
		return fmt.Errorf("failed to read description: %w", err)
	}

	fmt.Print("Enter cardholder name: ")
	cardholderName, err := ReadLine()
	if err != nil {
		return fmt.Errorf("failed to read cardholder name: %w", err)
	}

	fmt.Print("Enter card number: ")
	number, err := ReadLine()
	if err != nil {
		return fmt.Errorf("failed to read card number: %w", err)
	}

	fmt.Print("Enter brand: ")
	brand, err := ReadLine()
	if err != nil {
		return fmt.Errorf("failed to read brand: %w", err)
	}

	fmt.Print("Enter expiration month (1-12): ")
	monthStr, err := ReadLine()
	if err != nil {
		return fmt.Errorf("failed to read expiration month: %w", err)
	}

	fmt.Print("Enter expiration year: ")
	yearStr, err := ReadLine()
	if err != nil {
		return fmt.Errorf("failed to read expiration year: %w", err)
	}

	fmt.Print("Enter security code: ")
	securityCode, err := ReadPassword()
	if err != nil {
		return fmt.Errorf("failed to read security code: %w", err)
	}

	if h.recordService == nil {
		return fmt.Errorf("record service not initialized (P0)")
	}
	params := model.CreateCardParams{
		Name:            name,
		Description:     description,
		CardholderName:  cardholderName,
		Number:          number,
		Brand:           brand,
		ExpirationMonth: atoiOrZero(monthStr),
		ExpirationYear:  atoiOrZero(yearStr),
		SecurityCode:    securityCode,
	}
	if err := h.recordService.CreateCard(ctx, params); err != nil {
		return err
	}
	output := map[string]interface{}{
		"status":  "success",
		"message": "Card saved successfully",
		"type":    "card",
	}
	return PrintJSON(output)
}

func (h *RecordHandler) GetCard(ctx context.Context, id string) error {
	if h.recordService == nil {
		return fmt.Errorf("record service not initialized (P0)")
	}
	record, err := h.recordService.GetCard(ctx, id)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("get card failed", "err", err, "id", id)
		}
		return err
	}
	output := map[string]interface{}{
		"status": "success",
		"type":   "card",
		"data":   record,
	}
	return PrintJSON(output)
}

func (h *RecordHandler) ListCards(ctx context.Context) error {
	if h.recordService == nil {
		if h.logger != nil {
			h.logger.Error("record service not initialized")
		}
		return fmt.Errorf("record service not initialized (P0)")
	}
	records, err := h.recordService.ListCards(ctx)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("list cards failed", "err", err)
		}
		return err
	}
	output := map[string]interface{}{
		"status": "success",
		"type":   "card",
		"count":  len(records),
		"data":   records,
	}
	return PrintJSON(output)
}

func (h *RecordHandler) Delete(ctx context.Context, id string) error {
	if h.recordService == nil {
		if h.logger != nil {
			h.logger.Error("record service not initialized")
		}
		return fmt.Errorf("record service not initialized (P0)")
	}
	if err := h.recordService.DeleteLogin(ctx, id); err != nil {
		if h.logger != nil {
			h.logger.Error("delete record failed", "err", err, "id", id)
		}
		return err
	}
	output := map[string]interface{}{
		"status":  "success",
		"message": "Record deleted successfully",
		"id":      id,
	}
	return PrintJSON(output)
}

func (h *RecordHandler) UpdateLogin(ctx context.Context, id string) error {
	fmt.Print("Enter name: ")
	name, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read name failed", "err", err)
		}
		return fmt.Errorf("failed to read name: %w", err)
	}

	fmt.Print("Enter description: ")
	description, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read description failed", "err", err)
		}
		return fmt.Errorf("failed to read description: %w", err)
	}

	fmt.Print("Enter login: ")
	login, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read login failed", "err", err)
		}
		return fmt.Errorf("failed to read login: %w", err)
	}

	fmt.Print("Enter password: ")
	password, err := ReadPassword()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read password failed", "err", err)
		}
		return fmt.Errorf("failed to read password: %w", err)
	}

	fmt.Print("Enter links (comma separated, optional): ")
	linksStr, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read links failed", "err", err)
		}
		return fmt.Errorf("failed to read links: %w", err)
	}

	var links []string
	if linksStr != "" {
		for _, link := range strings.Split(linksStr, ",") {
			links = append(links, strings.TrimSpace(link))
		}
	}

	if h.recordService == nil {
		if h.logger != nil {
			h.logger.Error("record service not initialized")
		}
		return fmt.Errorf("record service not initialized (P0)")
	}

	params := model.CreateLoginParams{
		Name:        name,
		Description: description,
		Login:       login,
		Password:    password,
		Links:       links,
	}

	if err := h.recordService.UpdateLogin(ctx, id, params); err != nil {
		if h.logger != nil {
			h.logger.Error("update login failed", "err", err, "id", id)
		}
		return err
	}

	output := map[string]interface{}{
		"status":  "success",
		"message": "Login updated successfully",
		"type":    "login",
		"id":      id,
	}

	return PrintJSON(output)
}

func (h *RecordHandler) UpdateBinary(ctx context.Context, id string) error {
	fmt.Print("Enter name: ")
	name, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read name failed", "err", err)
		}
		return fmt.Errorf("failed to read name: %w", err)
	}

	fmt.Print("Enter description: ")
	description, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read description failed", "err", err)
		}
		return fmt.Errorf("failed to read description: %w", err)
	}

	fmt.Print("Enter file path: ")
	filePath, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read file path failed", "err", err)
		}
		return fmt.Errorf("failed to read file path: %w", err)
	}

	file, err := os.Open(filePath)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("open file failed", "err", err, "path", filePath)
		}
		return fmt.Errorf("failed to open file: %w", err)
	}

	if h.recordService == nil {
		file.Close()
		return fmt.Errorf("record service not initialized (P0)")
	}

	fileInfo, err := file.Stat()
	if err != nil {
		file.Close()
		if h.logger != nil {
			h.logger.Error("stat file failed", "err", err, "path", filePath)
		}
		return fmt.Errorf("failed to get file info: %w", err)
	}
	fileSize := fileInfo.Size()

	params := model.CreateBinaryParams{
		Name:        name,
		Description: description,
		Data:        file,
	}

	if err := h.recordService.UpdateBinary(ctx, id, params); err != nil {
		if h.logger != nil {
			h.logger.Error("update binary failed", "err", err, "path", filePath, "id", id)
		}
		return err
	}

	output := map[string]interface{}{
		"status":  "success",
		"message": "Binary file updated successfully",
		"type":    "binary",
		"id":      id,
		"size":    fileSize,
	}

	return PrintJSON(output)
}

func (h *RecordHandler) UpdateNote(ctx context.Context, id string) error {
	fmt.Print("Enter name: ")
	name, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read name failed", "err", err)
		}
		return fmt.Errorf("failed to read name: %w", err)
	}

	fmt.Print("Enter description: ")
	description, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read description failed", "err", err)
		}
		return fmt.Errorf("failed to read description: %w", err)
	}

	fmt.Print("Enter note text: ")
	text, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read text failed", "err", err)
		}
		return fmt.Errorf("failed to read text: %w", err)
	}

	if h.recordService == nil {
		if h.logger != nil {
			h.logger.Error("record service not initialized")
		}
		return fmt.Errorf("record service not initialized (P0)")
	}

	params := model.CreateNoteParams{
		Name:        name,
		Description: description,
		Text:        text,
	}
	if err := h.recordService.UpdateNote(ctx, id, params); err != nil {
		if h.logger != nil {
			h.logger.Error("update note failed", "err", err, "id", id)
		}
		return err
	}
	output := map[string]interface{}{
		"status":  "success",
		"message": "Note updated successfully",
		"type":    "note",
		"id":      id,
	}
	return PrintJSON(output)
}

func (h *RecordHandler) UpdateCard(ctx context.Context, id string) error {
	fmt.Print("Enter name: ")
	name, err := ReadLine()
	if err != nil {
		return fmt.Errorf("failed to read name: %w", err)
	}

	fmt.Print("Enter description: ")
	description, err := ReadLine()
	if err != nil {
		return fmt.Errorf("failed to read description: %w", err)
	}

	fmt.Print("Enter cardholder name: ")
	cardholderName, err := ReadLine()
	if err != nil {
		return fmt.Errorf("failed to read cardholder name: %w", err)
	}

	fmt.Print("Enter card number: ")
	number, err := ReadLine()
	if err != nil {
		return fmt.Errorf("failed to read card number: %w", err)
	}

	fmt.Print("Enter brand: ")
	brand, err := ReadLine()
	if err != nil {
		return fmt.Errorf("failed to read brand: %w", err)
	}

	fmt.Print("Enter expiration month (1-12): ")
	monthStr, err := ReadLine()
	if err != nil {
		return fmt.Errorf("failed to read expiration month: %w", err)
	}

	fmt.Print("Enter expiration year: ")
	yearStr, err := ReadLine()
	if err != nil {
		return fmt.Errorf("failed to read expiration year: %w", err)
	}

	fmt.Print("Enter security code: ")
	securityCode, err := ReadPassword()
	if err != nil {
		return fmt.Errorf("failed to read security code: %w", err)
	}

	if h.recordService == nil {
		return fmt.Errorf("record service not initialized (P0)")
	}
	params := model.CreateCardParams{
		Name:            name,
		Description:     description,
		CardholderName:  cardholderName,
		Number:          number,
		Brand:           brand,
		ExpirationMonth: atoiOrZero(monthStr),
		ExpirationYear:  atoiOrZero(yearStr),
		SecurityCode:    securityCode,
	}
	if err := h.recordService.UpdateCard(ctx, id, params); err != nil {
		if h.logger != nil {
			h.logger.Error("update card failed", "err", err, "id", id)
		}
		return err
	}
	output := map[string]interface{}{
		"status":  "success",
		"message": "Card updated successfully",
		"type":    "card",
		"id":      id,
	}
	return PrintJSON(output)
}
