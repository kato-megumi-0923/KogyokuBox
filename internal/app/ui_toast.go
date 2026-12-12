package app

import (
	"time"

	"github.com/egoist/mygo/plugins/glass"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *nativeApp) showToast(message string) {
	a.showToastAction(message, "", nil)
}

// showToastWithHint 的提示行只给彩蛋或状态说明用。
func (a *nativeApp) showToastWithHint(message, hint string) {
	a.showToastAction(message, hint, nil)
}

// showToastAction 弹出液态玻璃顶部轻提示；传入 onClick 时整卡可点击并在右侧显示轻量化箭头。
func (a *nativeApp) showToastAction(message, hint string, onClick func()) {
	a.toastText = message
	a.toastHint = hint
	a.toastAction = onClick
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
	hold := 1850 * time.Millisecond
	if onClick != nil {
		hold = 3800 * time.Millisecond
	}
	time.AfterFunc(hold, func() {
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			if a.toastSeq != seq {
				return
			}
			a.dismissToast()
		})
	})
}

func (a *nativeApp) dismissToast() {
	if a.toastIn != nil {
		a.toastIn.Play([]ui.Keyframe{
			{At: 0, Value: a.toastIn.Get()},
			{At: 200 * time.Millisecond, Value: 0, Ease: ui.CubicBezier(.4, 0, 1, 1)},
		})
	} else {
		a.toastText = ""
		a.toastHint = ""
		a.toastAction = nil
		a.invalidate()
	}
}

// toastOverlay 是液态玻璃风格的顶部轻提示浮卡（位于顶栏正下方居中）：
// 左侧小狐狸徽章、右侧主副文案自适应排版；支持整卡点击跳转，周围空白不阻塞点击。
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
				mygostyle.Top(72), mygostyle.Left(0), mygostyle.Right(0),
				mygostyle.Align(mygostyle.Start),
				mygostyle.Justify(mygostyle.Center),
				mygostyle.ZIndex(999),
			).Children(func() {
				tint := mygostyle.RGBA(250, 251, 255, 0.52)
				border := mygostyle.RGBA(15, 23, 42, 0.10)
				iconBG := mygostyle.RGBA(255, 255, 255, 0.62)
				iconBorder := mygostyle.RGBA(15, 23, 42, 0.07)
				shadow := mygostyle.BoxShadow{X: 0, Y: 12, Blur: 32, Color: mygostyle.RGBA(15, 23, 42, 0.14)}
				if a.dark {
					tint = mygostyle.RGBA(22, 24, 30, 0.58)
					border = mygostyle.RGBA(255, 255, 255, 0.16)
					iconBG = mygostyle.RGBA(255, 255, 255, 0.08)
					iconBorder = mygostyle.RGBA(255, 255, 255, 0.12)
					shadow = mygostyle.BoxShadow{X: 0, Y: 14, Blur: 36, Color: mygostyle.RGBA(0, 0, 0, 0.45)}
				}
				cardAttrs := []mygostyle.Attr{
					mygostyle.MinWidth(220),
					mygostyle.MaxWidth(380),
					mygostyle.Radius(18),
					mygostyle.Overflow(mygostyle.Clip),
					mygostyle.BorderWidth(1),
					mygostyle.BorderColor(border),
					mygostyle.Shadow(shadow),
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
							mygostyle.Translate(0, -10*out),
							mygostyle.Scale(1-0.06*out),
							mygostyle.Opacity(alpha),
						)
					}),
				}
				renderBody := func(clickable bool) {
					ui.Row().Style(
						mygostyle.Padding(11, 15, 11, 12),
						mygostyle.Gap(11),
						mygostyle.Align(mygostyle.Center),
					).Children(func() {
						ui.Box().Style(
							mygostyle.Width(38), mygostyle.Height(38),
							mygostyle.Radius(11),
							mygostyle.NoShrink(true),
							mygostyle.Background(iconBG),
							mygostyle.BorderWidth(1),
							mygostyle.BorderColor(iconBorder),
							mygostyle.Align(mygostyle.Center),
							mygostyle.Justify(mygostyle.Center),
						).Children(func() {
							if bmp := a.iconBitmap(a.currentIconVariant(), 96); bmp != nil {
								ui.Image(bmp).Fit(ui.Contain).Style(mygostyle.Width(30), mygostyle.Height(30))
							}
						})
						ui.Column().Style(
							mygostyle.Gap(2),
							mygostyle.Align(mygostyle.Start),
							mygostyle.Justify(mygostyle.Center),
						).Children(func() {
							ui.Text(a.toastText).Style(
								mygostyle.FontSize(13.5),
								mygostyle.FontWeight(mygostyle.Bold),
								mygostyle.TextColor(a.pal.ink),
							)
							if a.toastHint != "" {
								ui.Text(a.toastHint).Style(
									mygostyle.FontSize(11.5),
									mygostyle.TextColor(a.pal.muted),
								)
							}
						})
						if clickable {
							ui.Text("›").Style(
								mygostyle.FontSize(18),
								mygostyle.TextColor(a.pal.muted),
								mygostyle.Margin(0, 0, 1, 2),
								mygostyle.NoShrink(true),
							)
						}
					})
				}
				ui.Dynamic(func() {
					_ = a.rev.Get()
					action := a.toastAction
					if action != nil {
						btn := motionButton().Label("toast-card").Style(append(cardAttrs,
							mygostyle.Padding(0),
							mygostyle.Background(mygostyle.Transparent),
						)...).Material(glass.Glass{
							Style:   glass.Regular,
							Tint:    tint,
							Clarity: 0.65,
						}).Children(func() {
							renderBody(true)
						})
						btn.OnClick(func() {
							a.dismissToast()
							action()
						})
						return
					}
					ui.Box().Label("toast-card").Style(cardAttrs...).Material(glass.Glass{
						Style:   glass.Regular,
						Tint:    tint,
						Clarity: 0.65,
					}).Children(func() {
						renderBody(false)
					})
				})
			})
		})
	})
}
