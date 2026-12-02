package components

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"sync"

	"github.com/egoist/mygo/ui"
)

func ListRow(c *ui.Context, title, sub string, trailing func()) ui.Element {
	row := ui.Row(c).Padding(12, 14).Gap(12).AlignItems(ui.Center)
	row.Radius(14).Background(RowFill).Border(1, GlassBorder)
	row.Children(func() {
		ui.Column(c).Grow(1).Gap(3).Children(func() {
			ui.Text(c, title).FontSize(13).FontWeight(600).SingleLine().TextColor(White(0.95))
			ui.Text(c, sub).FontSize(11.5).SingleLine().TextColor(White(0.42))
		})
		if trailing != nil {
			trailing()
		}
	})
	return row
}

var pictureCache = struct {
	sync.Mutex
	items map[string]*ui.Bitmap
}{items: map[string]*ui.Bitmap{}}

func cachedPicture(path string) *ui.Bitmap {
	if path == "" {
		return nil
	}
	pictureCache.Lock()
	defer pictureCache.Unlock()
	if bmp, ok := pictureCache.items[path]; ok {
		return bmp
	}
	bmp := Picture(path)
	if bmp != nil {
		pictureCache.items[path] = bmp
	}
	return bmp
}

func Picture(path string) *ui.Bitmap {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return PictureBytes(data)
}

func PictureBytes(data []byte) *ui.Bitmap {
	if len(data) == 0 {
		return nil
	}
	bmp, err := ui.DecodeBitmap(data)
	if err != nil {
		return nil
	}
	return bmp
}

func ModIcon(c *ui.Context, data []byte, size float32) ui.Element {
	box := ui.Box(c).Size(size, size).Radius(10).Clip().Shrink(0).
		Background(ui.RGBA(10, 6, 20, 0.55)).Border(1, GlassBorder)
	box.Children(func() {
		if bmp := cachedPictureBytes(data); bmp != nil {
			ui.Image(c, bmp).Size(size, size).Fit(ui.Cover)
			return
		}
		ui.Box(c).Fill().Center().Children(func() {
			ui.Icon(c, IconBox).FontSize(size * 0.42).TextColor(White(0.35))
		})
	})
	return box
}

func cachedPictureBytes(data []byte) *ui.Bitmap {
	if len(data) == 0 {
		return nil
	}
	sum := sha256.Sum256(data)
	key := hex.EncodeToString(sum[:16])
	pictureCache.Lock()
	defer pictureCache.Unlock()
	if bmp, ok := pictureCache.items[key]; ok {
		return bmp
	}
	bmp := PictureBytes(data)
	if bmp != nil {
		pictureCache.items[key] = bmp
	}
	return bmp
}

func FitWidthImage(c *ui.Context, key string, data []byte, width, radius float32) ui.Element {
	height := width * 0.5625
	if bmp := cachedKeyedPicture(key, data); bmp != nil {
		if w, h := bmp.Size(); w > 0 {
			height = width * float32(h) / float32(w)
		}
	}
	box := ui.Box(c).Width(width).Height(height).Radius(radius).Clip().Shrink(0).
		Background(ui.RGBA(10, 6, 20, 0.55)).Border(1, GlassBorder)
	box.Children(func() {
		if bmp := cachedKeyedPicture(key, data); bmp != nil {
			ui.Image(c, bmp).FillWidth().Height(height).Fit(ui.Cover)
			return
		}
		ui.Box(c).Fill().Center().Children(func() {
			ui.Icon(c, IconBox).FontSize(height * 0.18).TextColor(White(0.30))
		})
	})
	return box
}

func cachedKeyedPicture(key string, data []byte) *ui.Bitmap {
	if key == "" {
		return cachedPictureBytes(data)
	}
	pictureCache.Lock()
	defer pictureCache.Unlock()
	if bmp, ok := pictureCache.items[key]; ok {
		return bmp
	}
	bmp := PictureBytes(data)
	if bmp != nil {
		pictureCache.items[key] = bmp
	}
	return bmp
}
