package gui

import (
	"path/filepath"
	"testing"

	fx "pvfforge/internal/presenter/presentertest"
	"pvfforge/internal/pvfpkg"
)

func TestStorePageExportSourceAndImportFlow(t *testing.T) {
	h := startPages(t, false)
	h.a.p.Service().SetStore(pvfpkg.NewStore(t.TempDir()))

	// 1. Open 「素材商店」 -> 「打包导出分享」 and export an item to a local repo directory.
	repoDir := t.TempDir()
	exportedZip := filepath.Join(repoDir, "coat.pvfpkg.zip")
	h.dialogs.save = exportedZip

	h.click("素材商店")
	h.click("打包导出分享")
	h.fill("导出入口", fx.Coat)
	h.fill("包名称", "测试羊毛背心包")
	h.fill("包作者", "gui-tester")
	h.click("选择保存位置并导出…")
	h.settle()
	h.wants("打包完成", "coat.pvfpkg.zip")

	// 2. Switch to 「订阅源管理」, add repoDir as a local store source.
	h.click("订阅源管理")
	h.fill("订阅源名称", "本地测试库")
	h.fill("订阅源地址", repoDir)
	h.click("添加源")
	h.settle()
	h.wants("本地测试库", "已启用")

	// 3. Switch back to 「素材浏览与导入」, find and select the exported package.
	h.click("素材浏览与导入")
	h.settle()
	h.wants("测试羊毛背心包")
	h.click("测试羊毛背心包")
	h.settle()

	// Dry-run preview runs automatically and detects code 10018 collision -> remaps it.
	h.wants("试装预检通过", "已自动避让冲突", "确认导入到暂存区")

	// 4. Commit import into staging and verify staged files increased!
	beforeStaged := h.a.info.Peek().StagedFiles
	h.click("确认导入到暂存区")
	h.settle()
	if after := h.a.info.Peek().StagedFiles; after <= beforeStaged {
		t.Fatalf("expected staged files to increase after store import (before=%d, after=%d)", beforeStaged, after)
	}
}
