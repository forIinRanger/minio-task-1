package src

import (
	"context"

	"github.com/minio/minio-go/v7"
)

// NewClient создаёт и возвращает клиент MinIO.
// Параметры подключения:
//   - endpoint: "localhost:9000"
//   - accessKey: "minioadmin"
//   - secretKey: "minioadmin"
//   - useSSL: false
//
// Используйте minio.New(endpoint, &minio.Options{...}).
// При ошибке возвращайте её вторым значением.
func NewClient(endpoint, accessKey, secretKey string, useSSL bool) (*minio.Client, error) {
	// TODO: реализуйте создание клиента MinIO
	panic("not implemented")
}

// CreateBucket создаёт новый bucket с указанным именем.
// Если bucket уже существует — это НЕ должно считаться ошибкой
// (используйте client.BucketExists для проверки).
// Регион можно передавать пустой строкой — MinIO примет значение по умолчанию.
func CreateBucket(ctx context.Context, client *minio.Client, bucketName string) error {
	// TODO: реализуйте создание bucket
	panic("not implemented")
}

// UploadFile загружает локальный файл в указанный bucket под именем objectName.
// contentType можно передавать пустой строкой — тогда MinIO определит сам.
// Используйте client.FPutObject.
func UploadFile(ctx context.Context, client *minio.Client, bucketName, objectName, filePath, contentType string) error {
	// TODO: реализуйте загрузку файла
	panic("not implemented")
}

// ListObjects возвращает список имён всех объектов в bucket.
// Используйте client.ListObjects, который возвращает канал.
// Если bucket пуст — возвращайте пустой слайс, а не nil.
func ListObjects(ctx context.Context, client *minio.Client, bucketName string) ([]string, error) {
	// TODO: реализуйте получение списка объектов
	panic("not implemented")
}

// DownloadFile скачивает объект из bucket и сохраняет его в локальный файл по пути destPath.
// Используйте client.FGetObject.
func DownloadFile(ctx context.Context, client *minio.Client, bucketName, objectName, destPath string) error {
	// TODO: реализуйте скачивание файла
	panic("not implemented")
}

// DeleteObject удаляет объект из bucket.
// Используйте client.RemoveObject.
func DeleteObject(ctx context.Context, client *minio.Client, bucketName, objectName string) error {
	// TODO: реализуйте удаление объекта
	panic("not implemented")
}
