package app

import (
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *nativeApp) showToast(message string) {
	a.showToastWithHint(message, "")
}

// showToastWithHint 的提示行只给彩蛋用；普通提示不该带"连点 5 次"这类说明。
func (a *nativeApp) showToastWithHint(message, hint string) {
	a.toastText = message
	a.toastHint = hint
	a.toastSeq++
	seq := a.toastSeq
	if a.toastIn != nil {
		a.toastIn.Jump(0)
		a.toastIn.Play([]ui.Keyframe{
			{At: 0, Value: 0},
			{At: 260 * time.Millisecond, Value: 1, Ease: ui.CubicBezier(.22, 1.18, .36, 1)},
		})
	}
	a.invalidate()
	if a.win == nil {
		return
	}
	time.AfterFunc(1850*time.Millisecond, func() {
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			if a.toastSeq != seq {
				return
			}
			if a.toastIn != nil {
				a.toastIn.Play([]ui.Keyframe{
					{At: 0, Value: a.toastIn.Get()},
					{At: 220 * time.Millisecond, Value: 0, Ease: ui.CubicBezier(.4, 0, 1, 1)},
				})
			} else {
				a.toastText = ""
				a.toastHint = ""
				a.invalidate()
			}
		})
	})
}

// toastOverlay 是 Apple macOS / iPadOS 风格的画面正中 HUD 浮卡：
// 展示刚切换好的小狐狸图标与提示文案，中心弹性弹出、停留后轻缩淡出，不阻塞点击。
func (a *nativeApp) toastOverlay() {
	if a.toastIn == nil {
		return
	}
	ui.DynamicOn(func() bool { return a.toastIn.Get() > 0.001 }, func(visible bool) {
		if !visible {
			return
		}
		ui.Overlay(func() {
			ui.Row().PassThrough(true).Style(
				mygostyle.Position(mygostyle.Absolute),
				mygostyle.Top(0), mygostyle.Bottom(0), mygostyle.Left(0), mygostyle.Right(0),
				mygostyle.Align(mygostyle.Center),
				mygostyle.Justify(mygostyle.Center),
				mygostyle.ZIndex(999),
			).Children(func() {
				ui.Column().Style(
					mygostyle.Width(232),
					mygostyle.Padding(24, 20, 20, 20),
					mygostyle.Gap(8),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Radius(24),
					mygostyle.Background(a.pal.paper),
					mygostyle.BorderWidth(1),
					mygostyle.BorderColor(a.pal.accent.Mix(a.pal.line, 0.55)),
					mygostyle.Shadow(mygostyle.BoxShadow{Y: 16, Blur: 42, Color: mygostyle.RGBA(0, 0, 0, 0.22)}),
					mygostyle.Dynamic(func() mygostyle.Attr {
						p := a.toastIn.Get()
						out := 1 - p
						alpha := p
						if alpha < 0 {
							alpha = 0
						}
						if alpha > 1 {
							alpha = 1
						}
						return mygostyle.Of(
							mygostyle.Scale(1-0.16*out),
							mygostyle.Opacity(alpha),
						)
					}),
				).Children(func() {
					ui.Dynamic(func() {
						_ = a.rev.Get()
						ui.Box().Style(
							mygostyle.Width(84), mygostyle.Height(84),
							mygostyle.Radius(20),
							mygostyle.Background(a.pal.accentSoft),
							mygostyle.Align(mygostyle.Center),
							mygostyle.Justify(mygostyle.Center),
							mygostyle.Margin(0, 0, 6, 0),
						).Children(func() {
							if bmp := a.iconBitmap(a.currentIconVariant(), 144); bmp != nil {
								ui.Image(bmp).Fit(ui.Contain).Style(mygostyle.Width(72), mygostyle.Height(72))
							}
						})
						ui.Text(a.toastText).Style(mygostyle.FontSize(14.5), mygostyle.FontWeight(mygostyle.Bold), mygostyle.TextColor(a.pal.ink), mygostyle.NoWrap(true))
						if a.toastHint != "" {
							ui.Text(a.toastHint).Style(mygostyle.FontSize(11.5), mygostyle.TextColor(a.pal.muted), mygostyle.NoWrap(true))
						}
					})
				})
			})
		})
	})
}
