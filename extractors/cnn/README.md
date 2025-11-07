# CNN视频提取器

这是一个用于从CNN（美国有线电视新闻网）网站下载视频的提取器。

## 功能特点

- 支持从CNN网站提取视频
- 自动识别多种视频质量
- 支持多种视频格式（MP4等）
- 自动获取视频标题和元数据

## 使用方法

### 基本用法

```bash
annie https://www.cnn.com/videos/...
```

### 查看可用的视频质量

```bash
annie -i https://www.cnn.com/videos/...
```

### 下载指定质量

```bash
annie -f [质量ID] https://www.cnn.com/videos/...
```

## 实现细节

提取器支持以下功能：

1. **视频标题提取**：从页面的og:title meta标签中提取视频标题
2. **视频ID识别**：通过data-video-id或videoId字段识别视频
3. **多质量支持**：支持不同分辨率和比特率的视频流
4. **API数据解析**：从video resource API获取视频配置
5. **回退机制**：当API方式失败时，尝试直接从HTML中提取视频URL

## 代码结构

```
cnn/
├── cnn.go         # 主提取器实现
├── cnn_test.go    # 单元测试
└── README.md      # 本文档
```

## 技术实现

提取器使用以下方法提取视频：

1. 获取视频页面HTML
2. 解析og:title标签获取视频标题
3. 提取video-id或videoId
4. 请求视频配置API
5. 解析JSON响应，提取所有可用的视频流
6. 为每个质量级别创建Stream对象
7. 返回Data结构供下载器使用

## 依赖项

- `github.com/iawia002/annie/extractors/types` - 提取器类型定义
- `github.com/iawia002/annie/request` - HTTP请求工具
- `github.com/iawia002/annie/utils` - 通用工具函数

## 注意事项

- 部分CNN视频可能需要地理位置验证
- 某些视频可能有版权限制
- 建议遵守CNN的使用条款

## 示例

```go
package main

import (
    "github.com/iawia002/annie/extractors/cnn"
    "github.com/iawia002/annie/extractors/types"
)

func main() {
    extractor := cnn.New()
    data, err := extractor.Extract("https://www.cnn.com/videos/...", types.Options{})
    if err != nil {
        panic(err)
    }
    // 使用data进行下载
}
```
