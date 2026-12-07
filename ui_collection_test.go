package main

import "testing"

// 卡片网格按列数算行数；窗口缩放或详情开合改变列数时，行缓存必须跟着重建，
// 否则 ui.List 还停在旧行数，后面的奇波没有行可放。
func TestCollectionViewSyncTracksRowCount(t *testing.T) {
	var v collectionView
	v.sync(20, 3)
	if len(v.gridRows) != 3 || v.lastRows != 3 {
		t.Fatalf("first sync rows=%d lastRows=%d, want 3", len(v.gridRows), v.lastRows)
	}

	v.sync(20, 5)
	if len(v.gridRows) != 5 || v.lastRows != 5 {
		t.Fatalf("after growing rows=%d lastRows=%d, want 5", len(v.gridRows), v.lastRows)
	}
	for i, row := range v.gridRows {
		if row != i {
			t.Fatalf("row %d is %d", i, row)
		}
	}

	v.sync(20, 5)
	if len(v.gridRows) != 5 {
		t.Fatalf("same rows rebuilt to %d, want 5", len(v.gridRows))
	}
}
