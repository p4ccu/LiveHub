# 测试执行报告

- 时间：2026-12-31 01:19:27
- 分支/提交：main @ dc490ec

| 层 | 命令 | 结果 | 耗时 | 备注 |
|---|---|---|---|---|
| L1 静态与类型 | `bash -n / JSON / compose config / dockerfile-check / hadolint / 前端 --static` | 通过 | 2s |  |
| L2 单元 | `test-backend.sh --unit / test-frontend.sh --unit` | 通过 | 1s |  |
| L3 功能 | `test-backend.sh --functional / test-frontend.sh --functional` | 通过 | 1s |  |
| L4 回归 | `test-backend.sh --regression / test-frontend.sh --regression` | 通过 | 1s |  |
| L5 环境与联动 | `compose config -q / git check-ignore .env / .dockerignore` | 通过 | 0s |  |

## 汇总
- 通过：5 ｜ 失败：0 ｜ 跳过：0
- 结论：全绿（退出码 0）

## 剩余风险
- 无（五层均实际执行）

## 作者元数据问题排查（生产只读检查）
- 生产 Router 日志：XHS 任务 author=""，原因为 xhs_pic_download 响应仅返回 picUrlArray/items，不含作者字段；Douyin 任务 author=7753天天😽 已成功提取并分发
- macOS：/Applications/LiveHubMac.app 已包含 author 元数据代码（二进制含 com.apple.quicktime.artist / videoWithAuthorMetadata）；XHS 与 Douyin 两个任务状态均为 succeeded
- 修复：XHS 上游缺作者时兜底请求分享页 HTML，匹配笔记 user.nickName（避开评论者 nickname），失败不影响主解析；main.go 开启 FetchPageAuthor
- 新增 TestXHSPageAuthorFallback / TestParseXHSAuthorFromHTMLPrefersNoteAuthor；五层测试 5/5 通过
- 注意：修复尚未部署到生产 Router；iOS Photos 信息面板不展示作者字段，需导出原文件用 exiftool/mdls 验证
