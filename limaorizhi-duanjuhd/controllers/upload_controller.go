package controllers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"duanjuhouduan/config"
	"duanjuhouduan/database"
	"duanjuhouduan/models"
	"duanjuhouduan/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 允许的文件扩展名
var allowedImageExt = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".gif": true,
}
var allowedVideoExt = map[string]bool{
	".mp4": true, ".mkv": true, ".mov": true, ".avi": true, ".webm": true,
}

// validateMagicBytes 读取文件头部字节校验真实类型，防止伪装扩展名上传恶意文件
func validateMagicBytes(file multipart.File, mediaType string) error {
	header := make([]byte, 12)
	n, err := file.Read(header)
	if err != nil && err != io.EOF {
		return err
	}
	header = header[:n]

	switch mediaType {
	case "image":
		// JPEG: FF D8 FF
		// PNG: 89 50 4E 47
		// GIF: 47 49 46 38
		// WebP: 52 49 46 46 ?? ?? ?? ?? 57 45 42 50
		if len(header) >= 3 && header[0] == 0xFF && header[1] == 0xD8 && header[2] == 0xFF {
			return nil
		}
		if len(header) >= 4 && header[0] == 0x89 && header[1] == 0x50 && header[2] == 0x4E && header[3] == 0x47 {
			return nil
		}
		if len(header) >= 4 && header[0] == 0x47 && header[1] == 0x49 && header[2] == 0x46 && header[3] == 0x38 {
			return nil
		}
		if len(header) >= 12 && header[0] == 0x52 && header[1] == 0x49 && header[2] == 0x46 && header[3] == 0x46 &&
			header[8] == 0x57 && header[9] == 0x45 && header[10] == 0x42 && header[11] == 0x50 {
			return nil
		}
		return errors.New("非支持的图片格式")
	case "video":
		// MP4/MOV: 偏移 4-7 为 ftyp（66 74 79 70）
		// MKV/WebM: 1A 45 DF A3
		// AVI: 52 49 46 46 ?? ?? ?? ?? 41 56 49 20
		if len(header) >= 12 && header[4] == 0x66 && header[5] == 0x74 && header[6] == 0x79 && header[7] == 0x70 {
			return nil
		}
		if len(header) >= 4 && header[0] == 0x1A && header[1] == 0x45 && header[2] == 0xDF && header[3] == 0xA3 {
			return nil
		}
		if len(header) >= 12 && header[0] == 0x52 && header[1] == 0x49 && header[2] == 0x46 && header[3] == 0x46 &&
			header[8] == 0x41 && header[9] == 0x56 && header[10] == 0x49 && header[11] == 0x20 {
			return nil
		}
		return errors.New("非支持的视频格式")
	default:
		return errors.New("不支持的文件类型")
	}
}

// AdminUploadCover 上传封面图
// POST /admin/upload/cover  (multipart form: file=xxx.jpg)
func AdminUploadCover(c *gin.Context) {
	uploadFile(c, "covers", allowedImageExt, config.AppConf.MaxUploadSize, "image")
}

// AdminUploadVideo 上传视频文件
// POST /admin/upload/video  (multipart form: file=xxx.mp4)
func AdminUploadVideo(c *gin.Context) {
	uploadFile(c, "videos", allowedVideoExt, config.AppConf.MaxVideoSize, "video")
}

// uploadFile 通用上传逻辑（同时写入数据库）
func uploadFile(c *gin.Context, subDir string, allowedExt map[string]bool, maxSize int64, mediaType string) {
	savePath, url, originalName, ok := saveUploadedFile(c, subDir, allowedExt, maxSize, mediaType)
	if !ok {
		return // 错误响应已由 saveUploadedFile 发送
	}

	// 推断 MIME 类型
	ext := strings.ToLower(filepath.Ext(originalName))
	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	// 写入数据库
	media := models.Media{
		Filename:     filepath.Base(savePath),
		OriginalName: originalName,
		URL:          url,
		Type:         mediaType,
		Size:         0, // header.Size 在 saveUploadedFile 内部不可达，用文件信息补
		MimeType:     mimeType,
		SubDir:       subDir,
	}
	if info, err := os.Stat(savePath); err == nil {
		media.Size = info.Size()
	}
	if err := database.DB.Create(&media).Error; err != nil {
		// 数据库写入失败：删除已上传的物理文件，避免孤儿文件
		os.Remove(savePath)
		log.Printf("upload db create error: %v", err)
		utils.InternalError(c, "文件记录保存失败")
		return
	}

	utils.Success(c, gin.H{
		"url":           url,
		"filename":      filepath.Base(savePath),
		"size":          media.Size,
		"mime_type":     mimeType,
		"original_name": originalName,
		"media_id":      media.ID,
	})
}

// saveUploadedFile 通用文件保存逻辑（校验、命名、保存），uploadFile 和 uploadAvatarImage 共用
// 返回：保存路径、访问 URL、原始文件名
func saveUploadedFile(c *gin.Context, subDir string, allowedExt map[string]bool, maxSize int64, mediaType string) (savePath, url, originalName string, ok bool) {
	// MaxBytesReader 限制需包含 multipart 表单开销（boundary、headers 等），
	// 否则文件大小接近 maxSize 时 body 总量会超限导致上传失败
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSize+4096)

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		if strings.Contains(err.Error(), "request body too large") {
			utils.BadRequest(c, fmt.Sprintf("文件过大,最大允许 %dMB", maxSize/1024/1024))
		} else {
			utils.BadRequest(c, "文件获取失败: "+err.Error())
		}
		return "", "", "", false
	}
	defer file.Close()

	if header.Size > maxSize {
		utils.BadRequest(c, fmt.Sprintf("文件过大,最大允许 %dMB", maxSize/1024/1024))
		return "", "", "", false
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedExt[ext] {
		utils.BadRequest(c, "不支持的文件格式: "+ext)
		return "", "", "", false
	}

	if err := validateMagicBytes(file, mediaType); err != nil {
		utils.BadRequest(c, "文件内容与类型不符: "+err.Error())
		return "", "", "", false
	}
	if seeker, ok := file.(io.Seeker); ok {
		if _, err := seeker.Seek(0, io.SeekStart); err != nil {
			utils.InternalError(c, "文件读取失败")
			return "", "", "", false
		}
	} else {
		// 文件不支持 Seek：magic bytes 校验已消费前 12 字节，
		// 无法回退指针，保存将导致文件头部缺失，必须拒绝
		utils.InternalError(c, "文件不支持随机读取，无法保存")
		return "", "", "", false
	}

	randBytes := make([]byte, 8)
	if _, err := rand.Read(randBytes); err != nil {
		utils.InternalError(c, "随机数生成失败")
		return "", "", "", false
	}
	filename := fmt.Sprintf("%d_%s%s", time.Now().UnixNano(), hex.EncodeToString(randBytes), ext)

	saveDir := filepath.Join(config.AppConf.UploadDir, subDir)
	actualSavePath := filepath.Join(saveDir, filename)

	if err := os.MkdirAll(saveDir, 0755); err != nil {
		log.Printf("upload mkdir error: %v", err)
		utils.InternalError(c, "目录创建失败")
		return "", "", "", false
	}

	if err := c.SaveUploadedFile(header, actualSavePath); err != nil {
		log.Printf("upload save error: %v", err)
		utils.InternalError(c, "文件保存失败")
		return "", "", "", false
	}

	// 存储相对路径，由客户端拼接自身 BASE_URL 拼接完整地址
	// 避免 SERVER_BASE_URL=localhost 导致 Android/真机无法访问
	accessURL := fmt.Sprintf("/static/%s/%s", subDir, filename)
	return actualSavePath, accessURL, header.Filename, true
}

// AdminMediaList 媒体库列表
// GET /admin/media?type=image&page=1&size=20
func AdminMediaList(c *gin.Context) {
	mediaType := c.Query("type") // image / video, 空则全部
	page, size := parsePageParams(c)

	var medias []models.Media
	var total int64

	tx := database.DB.Model(&models.Media{})
	if mediaType == "image" || mediaType == "video" {
		tx = tx.Where("type = ?", mediaType)
	}

	if err := tx.Count(&total).Error; err != nil {
		utils.InternalError(c, "查询失败")
		return
	}
	err := tx.Order("created_at DESC").
		Offset((page - 1) * size).
		Limit(size).
		Find(&medias).Error

	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}

	utils.SuccessWithPage(c, medias, total, page, size)
}

// AdminMediaDelete 删除媒体文件
// DELETE /admin/media/:id
func AdminMediaDelete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}

	var media models.Media
	if err := database.DB.First(&media, id).Error; err != nil {
		// 使用 errors.Is 处理可能被包装的 ErrRecordNotFound
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(c, "文件不存在")
		} else {
			log.Printf("media query error: %v", err)
			utils.InternalError(c, "查询失败")
		}
		return
	}

	// 删除物理文件
	physicalPath := filepath.Join(config.AppConf.UploadDir, media.SubDir, media.Filename)
	if err := os.Remove(physicalPath); err != nil && !os.IsNotExist(err) {
		// 文件删除失败不阻止数据库删除，仅记录日志
		log.Printf("Warning: failed to delete file %s: %v", physicalPath, err)
	}

	// 删除数据库记录
	if err := database.DB.Delete(&media).Error; err != nil {
		log.Printf("media delete error: %v", err)
		utils.InternalError(c, "删除失败")
		return
	}

	utils.Success(c, nil)
}
