package cnn

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/iawia002/annie/extractors/types"
	"github.com/iawia002/annie/request"
	"github.com/iawia002/annie/utils"
)

type videoData struct {
	Files []struct {
		FileURL     string `json:"fileUrl"`
		Bitrate     int    `json:"bitrate"`
		Format      string `json:"format"`
		Width       int    `json:"width"`
		Height      int    `json:"height"`
	} `json:"files"`
}

type extractor struct{}

// New returns a CNN extractor.
func New() types.Extractor {
	return &extractor{}
}

// Extract is the main function to extract the data.
func (e *extractor) Extract(url string, option types.Options) ([]*types.Data, error) {
	html, err := request.Get(url, url, nil)
	if err != nil {
		return nil, err
	}

	// Extract video title
	title := utils.MatchOneOf(html, `<meta property="og:title" content="([^"]+)"`)
	videoTitle := "CNN Video"
	if title != nil && len(title) > 1 {
		videoTitle = title[1]
	}

	// Extract video ID or data
	videoID := utils.MatchOneOf(html, `data-video-id="([^"]+)"`)
	if videoID == nil || len(videoID) < 2 {
		// Try alternative pattern
		videoID = utils.MatchOneOf(html, `"videoId":"([^"]+)"`)
		if videoID == nil || len(videoID) < 2 {
			return nil, errors.New("无法找到视频ID")
		}
	}

	// Extract video config
	videoConfig := utils.MatchOneOf(html, `data-video-resource="([^"]+)"`)
	var videoURL string
	
	if videoConfig != nil && len(videoConfig) > 1 {
		// Get video API data
		configURL := strings.Replace(videoConfig[1], "&amp;", "&", -1)
		apiData, err := request.Get(configURL, url, nil)
		if err != nil {
			return nil, fmt.Errorf("获取视频配置失败: %w", err)
		}

		var data videoData
		if err := json.Unmarshal([]byte(apiData), &data); err != nil {
			return nil, fmt.Errorf("解析视频数据失败: %w", err)
		}

		streams := make(map[string]*types.Stream)
		
		// Process each video quality
		for _, file := range data.Files {
			if file.FileURL == "" {
				continue
			}

			quality := fmt.Sprintf("%dx%d", file.Width, file.Height)
			streamID := fmt.Sprintf("%d", file.Bitrate)
			
			ext := "mp4"
			if file.Format != "" {
				ext = file.Format
			}

			size, _ := request.Size(file.FileURL, url)
			
			streams[streamID] = &types.Stream{
				Parts: []*types.Part{
					{
						URL:  file.FileURL,
						Size: size,
						Ext:  ext,
					},
				},
				Quality: fmt.Sprintf("%s %dkbps", quality, file.Bitrate),
			}
		}

		if len(streams) == 0 {
			return nil, errors.New("未找到可用的视频流")
		}

		return []*types.Data{
			{
				Site:    "CNN cnn.com",
				Title:   videoTitle,
				Type:    types.DataTypeVideo,
				Streams: streams,
				URL:     url,
			},
		}, nil
	}

	// Fallback: try to find direct video URL
	videoURLMatch := utils.MatchOneOf(html, `"url":"(https?://[^"]+\.mp4[^"]*)"`)
	if videoURLMatch == nil || len(videoURLMatch) < 2 {
		videoURLMatch = utils.MatchOneOf(html, `<source src="([^"]+\.mp4[^"]*)"`)
	}
	
	if videoURLMatch != nil && len(videoURLMatch) > 1 {
		videoURL = strings.Replace(videoURLMatch[1], `\/`, `/`, -1)
		size, _ := request.Size(videoURL, url)
		
		streams := map[string]*types.Stream{
			"default": {
				Parts: []*types.Part{
					{
						URL:  videoURL,
						Size: size,
						Ext:  "mp4",
					},
				},
			},
		}

		return []*types.Data{
			{
				Site:    "CNN cnn.com",
				Title:   videoTitle,
				Type:    types.DataTypeVideo,
				Streams: streams,
				URL:     url,
			},
		}, nil
	}

	return nil, errors.New("无法提取视频URL")
}
