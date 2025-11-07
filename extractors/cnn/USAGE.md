# CNN视频提取器使用指南

## 快速开始

### 1. 下载CNN视频

```bash
# 下载单个视频
./annie https://www.cnn.com/videos/...

# 查看视频信息而不下载
./annie -i https://www.cnn.com/videos/...

# 以JSON格式查看提取的数据
./annie -j https://www.cnn.com/videos/...
```

### 2. 选择特定质量

```bash
# 查看可用质量
./annie -i https://www.cnn.com/videos/...

# 下载特定质量（使用stream ID）
./annie -f [stream_id] https://www.cnn.com/videos/...
```

### 3. 指定输出路径

```bash
# 指定输出目录
./annie -o /path/to/output https://www.cnn.com/videos/...

# 指定文件名
./annie -O "my_video.mp4" https://www.cnn.com/videos/...
```

### 4. 高级选项

```bash
# 使用多线程下载
./annie -m https://www.cnn.com/videos/...

# 指定线程数（默认10）
./annie -n 20 https://www.cnn.com/videos/...

# 调试模式
./annie -d https://www.cnn.com/videos/...
```

## 支持的CNN视频类型

提取器支持以下类型的CNN内容：

- 新闻视频
- 专题报道
- 采访和演讲
- 直播回放

## 常见问题

### Q: 为什么有些视频无法下载？

A: 可能的原因：
- 视频需要地理位置验证
- 视频受版权保护
- 网站结构发生变化

### Q: 如何选择最佳质量？

A: 使用 `-i` 选项查看所有可用质量，然后选择分辨率最高的：

```bash
./annie -i https://www.cnn.com/videos/...
```

### Q: 下载速度慢怎么办？

A: 尝试使用多线程下载：

```bash
./annie -m -n 20 https://www.cnn.com/videos/...
```

### Q: 如何设置自定义Cookie？

A: 使用 `-c` 选项：

```bash
./annie -c "your_cookie_string" https://www.cnn.com/videos/...
```

## 技术细节

### 提取流程

1. 获取视频页面HTML
2. 提取视频标题（从og:title）
3. 识别视频ID（data-video-id或videoId）
4. 请求视频配置API
5. 解析视频流信息
6. 返回所有可用质量的视频流

### 支持的格式

- MP4（主要格式）
- 其他格式（根据CNN提供的内容）

### 数据结构

每个提取的视频包含：
- **Site**: "CNN cnn.com"
- **Title**: 视频标题
- **Type**: "video"
- **Streams**: 包含所有可用质量的映射
  - 每个流包含：URL、大小、扩展名、质量描述

## 示例输出

```json
{
  "site": "CNN cnn.com",
  "title": "新闻标题",
  "type": "video",
  "streams": {
    "1000000": {
      "quality": "1920x1080 1000000kbps",
      "parts": [
        {
          "url": "https://...",
          "size": 12345678,
          "ext": "mp4"
        }
      ]
    },
    "500000": {
      "quality": "1280x720 500000kbps",
      "parts": [...]
    }
  }
}
```

## 注意事项

1. **遵守版权**：请确保您下载的内容符合CNN的使用条款
2. **网络限制**：某些地区可能无法访问CNN内容
3. **API变化**：如果CNN更新其网站结构，提取器可能需要更新
4. **合理使用**：避免过度频繁的请求

## 贡献

如果您发现问题或想要改进CNN提取器，欢迎提交Issue或Pull Request。

## 许可证

遵循项目主许可证（详见项目根目录LICENSE文件）
