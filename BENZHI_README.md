# geo-flash：地热单级闪蒸分离核算命令行工具

地热单级闪蒸分离核算：输入井口焓、质量流量与分离压力，输出闪蒸干度、蒸汽质量流量与分离器后盐水温度（基于 0.1-2.0 MPa 钉死饱和表的水/蒸汽焓衡）。

## 构建 / 运行 / 测试

```text
go build -o geo-flash .
./geo-flash sep example/well-180c.json
go test ./...
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
