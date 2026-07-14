package services

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"duanjuhouduan/config"
)

// DefaultCoverURL 封面兑底图：截帧失败或无本地视频时使用
// 使用本地静态资源，避免依赖外部服务导致封面加载失败
const DefaultCoverURL = "/static/covers/default_cover.png"

// findFFmpeg 定位 ffmpeg 可执行文件
// 优先级：FFMPEG_PATH 环境变量 > PATH 查找 > 项目内 tools/ffmpeg.exe
func findFFmpeg() (string, error) {
	// 1. 配置的路径
	if config.AppConf.FFmpegPath != "" {
		if _, err := os.Stat(config.AppConf.FFmpegPath); err == nil {
			return config.AppConf.FFmpegPath, nil
		}
	}
	// 2. PATH 中查找
	if path, err := exec.LookPath("ffmpeg"); err == nil {
		return path, nil
	}
	// 3. 项目内 tools/ffmpeg.exe（相对工作目录）
	relPath := filepath.Join("tools", "ffmpeg.exe")
	if _, err := os.Stat(relPath); err == nil {
		abs, _ := filepath.Abs(relPath)
		return abs, nil
	}
	return "", fmt.Errorf("ffmpeg not found, install it or set FFMPEG_PATH in .env")
}

// ExtractCoverFromVideo 从视频中截取一帧作为封面图
// videoURL 为相对路径如 /static/videos/xxx.mp4
// 返回封面 URL 如 /static/covers/cover_xxx.jpg
func ExtractCoverFromVideo(videoURL string) (string, error) {
	// 仅处理本地上传的视频，外部 URL 不处理（可能超时或格式不支持）
	if !strings.HasPrefix(videoURL, "/static/") {
		return "", fmt.Errorf("only local videos supported, got: %s", videoURL)
	}

	ffmpegPath, err := findFFmpeg()
	if err != nil {
		return "", err
	}

	// URL → 本地文件路径：/static/videos/xxx.mp4 → uploads/videos/xxx.mp4
	relPath := strings.TrimPrefix(videoURL, "/static/")
	videoPath := filepath.Join(config.AppConf.UploadDir, relPath)

	// 路径穿越防护：确保解析后的绝对路径仍在上传目录内
	absUploadDir, err := filepath.Abs(config.AppConf.UploadDir)
	if err != nil {
		return "", fmt.Errorf("resolve upload dir failed: %w", err)
	}
	absVideoPath, err := filepath.Abs(videoPath)
	if err != nil || !strings.HasPrefix(absVideoPath, absUploadDir+string(filepath.Separator)) {
		return "", fmt.Errorf("path traversal detected: %s", videoURL)
	}

	if _, err := os.Stat(absVideoPath); err != nil {
		return "", fmt.Errorf("video file not found: %s", absVideoPath)
	}

	// 生成唯一封面文件名
	randBytes := make([]byte, 8)
	if _, err := rand.Read(randBytes); err != nil {
		return "", err
	}
	coverName := fmt.Sprintf("cover_%d_%s.jpg", time.Now().UnixNano(), hex.EncodeToString(randBytes))
	coverDir := filepath.Join(config.AppConf.UploadDir, "covers")
	if err := os.MkdirAll(coverDir, 0755); err != nil {
		return "", err
	}
	coverPath := filepath.Join(coverDir, coverName)

	// 截取第 1 秒的画面，缩放至 400px 宽
	// -ss 放在 -i 前面使用快速定位（input seeking），效率更高
	cmd := exec.Command(ffmpegPath,
		"-ss", "1",             // 定位到第 1 秒
		"-i", absVideoPath,      // 输入视频（绝对路径，防穿越）
		"-frames:v", "1",       // 只取 1 帧
		"-vf", "scale=400:-1",  // 缩放至 400px 宽，高度自适应
		"-q:v", "2",            // 高质量 JPEG
		"-update", "1",         // 覆盖输出（避免 image2 序列警告）
		"-y",                   // 覆盖已存在文件
		coverPath,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("ffmpeg extraction failed: %v, output: %s", err, string(output))
		// 清理可能产生的空文件
		os.Remove(coverPath)
		return "", fmt.Errorf("ffmpeg extraction failed: %w", err)
	}

	// 校验输出文件
	info, err := os.Stat(coverPath)
	if err != nil || info.Size() == 0 {
		os.Remove(coverPath)
		return "", fmt.Errorf("cover file not created or empty")
	}

	coverURL := fmt.Sprintf("/static/covers/%s", coverName)
	log.Printf("Cover extracted from video: %s -> %s", videoURL, coverURL)
	return coverURL, nil
}
