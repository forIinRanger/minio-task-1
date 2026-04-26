package tests

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/classroom/minio-task-1/src"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	endpoint  = "localhost:9000"
	accessKey = "minioadmin"
	secretKey = "minioadmin"
)

// uniqueBucketName генерирует уникальное имя bucket'а для каждого теста,
// чтобы тесты не мешали друг другу.
func uniqueBucketName(prefix string) string {
	return prefix + "-" + time.Now().Format("150405.000000")
}

func fileSHA256(t *testing.T, path string) string {
	t.Helper()
	f, err := os.Open(path)
	require.NoError(t, err)
	defer f.Close()

	h := sha256.New()
	_, err = io.Copy(h, f)
	require.NoError(t, err)
	return hex.EncodeToString(h.Sum(nil))
}

func TestNewClient(t *testing.T) {
	client, err := src.NewClient(endpoint, accessKey, secretKey, false)
	require.NoError(t, err, "NewClient должен создавать клиент без ошибок")
	require.NotNil(t, client, "клиент не должен быть nil")
}

func TestCreateBucket(t *testing.T) {
	ctx := context.Background()
	client, err := src.NewClient(endpoint, accessKey, secretKey, false)
	require.NoError(t, err)

	bucketName := uniqueBucketName("test-create")

	err = src.CreateBucket(ctx, client, bucketName)
	require.NoError(t, err, "CreateBucket не должен возвращать ошибку")

	exists, err := client.BucketExists(ctx, bucketName)
	require.NoError(t, err)
	assert.True(t, exists, "bucket должен реально существовать в MinIO после CreateBucket")

	// Повторный вызов не должен падать (bucket уже существует)
	err = src.CreateBucket(ctx, client, bucketName)
	assert.NoError(t, err, "повторный CreateBucket для существующего bucket не должен возвращать ошибку")
}

func TestUploadAndDownloadFile(t *testing.T) {
	ctx := context.Background()
	client, err := src.NewClient(endpoint, accessKey, secretKey, false)
	require.NoError(t, err)

	bucketName := uniqueBucketName("test-upload")
	require.NoError(t, src.CreateBucket(ctx, client, bucketName))

	// Создаём тестовый файл
	tmpDir := t.TempDir()
	srcPath := filepath.Join(tmpDir, "hello.txt")
	content := []byte("Hello, MinIO from Go!\nЭто тестовый файл.")
	require.NoError(t, os.WriteFile(srcPath, content, 0644))

	// Загружаем
	err = src.UploadFile(ctx, client, bucketName, "hello.txt", srcPath, "text/plain")
	require.NoError(t, err, "UploadFile не должен возвращать ошибку")

	// Скачиваем в другое место
	dstPath := filepath.Join(tmpDir, "downloaded.txt")
	err = src.DownloadFile(ctx, client, bucketName, "hello.txt", dstPath)
	require.NoError(t, err, "DownloadFile не должен возвращать ошибку")

	// Сверяем содержимое по хешу
	assert.Equal(t, fileSHA256(t, srcPath), fileSHA256(t, dstPath),
		"скачанный файл должен быть идентичен загруженному")
}

func TestListObjects(t *testing.T) {
	ctx := context.Background()
	client, err := src.NewClient(endpoint, accessKey, secretKey, false)
	require.NoError(t, err)

	bucketName := uniqueBucketName("test-list")
	require.NoError(t, src.CreateBucket(ctx, client, bucketName))

	// Пустой bucket
	objs, err := src.ListObjects(ctx, client, bucketName)
	require.NoError(t, err)
	assert.NotNil(t, objs, "для пустого bucket должен возвращаться пустой слайс, не nil")
	assert.Empty(t, objs, "пустой bucket не должен содержать объектов")

	// Загружаем несколько файлов
	tmpDir := t.TempDir()
	expected := []string{"file1.txt", "file2.txt", "file3.txt"}
	for _, name := range expected {
		path := filepath.Join(tmpDir, name)
		require.NoError(t, os.WriteFile(path, []byte("data: "+name), 0644))
		require.NoError(t, src.UploadFile(ctx, client, bucketName, name, path, ""))
	}

	objs, err = src.ListObjects(ctx, client, bucketName)
	require.NoError(t, err)
	assert.ElementsMatch(t, expected, objs, "список объектов должен совпадать с загруженными")
}

func TestDeleteObject(t *testing.T) {
	ctx := context.Background()
	client, err := src.NewClient(endpoint, accessKey, secretKey, false)
	require.NoError(t, err)

	bucketName := uniqueBucketName("test-delete")
	require.NoError(t, src.CreateBucket(ctx, client, bucketName))

	// Загружаем файл
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "to-delete.txt")
	require.NoError(t, os.WriteFile(path, []byte("delete me"), 0644))
	require.NoError(t, src.UploadFile(ctx, client, bucketName, "to-delete.txt", path, ""))

	// Удаляем
	err = src.DeleteObject(ctx, client, bucketName, "to-delete.txt")
	require.NoError(t, err, "DeleteObject не должен возвращать ошибку")

	// Проверяем, что объекта больше нет
	objs, err := src.ListObjects(ctx, client, bucketName)
	require.NoError(t, err)
	assert.NotContains(t, objs, "to-delete.txt", "удалённый объект не должен быть в списке")
}
