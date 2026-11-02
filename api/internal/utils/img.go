package utils

/* import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"net/http"
	"slices"
	"strings"

	"github.com/disintegration/imaging"
	"github.com/gogf/gf/v2/util/gconv"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

func ImgDecode(imgBytes []byte, opts ...imaging.DecodeOption) (img image.Image, err error) {
	reader := BytesReaderPoolGet(imgBytes)
	defer BytesReaderPoolPut(reader)
	// 必须import _ "image/gif"导入要处理的图片类型的包，否则会报错:image: unknown format
	// img, _, err = image.Decode(reader)
	img, err = imaging.Decode(reader, opts...)
	return
}

func ImgResize(img image.Image, width, height int, filter imaging.ResampleFilter) image.Image {
	widthOfNew := width
	heightOfNew := height
	ratioOfRaw := float64(img.Bounds().Dx()) / float64(img.Bounds().Dy())
	ratioOfResize := float64(width) / float64(height)
	if ratioOfRaw > ratioOfResize {
		heightOfNew = int(math.Round(float64(widthOfNew) / ratioOfRaw))
	} else {
		widthOfNew = int(math.Round(float64(heightOfNew) * ratioOfRaw))
	}
	return imaging.Resize(img, widthOfNew, heightOfNew, filter)
}

func ImgResizeFill(img image.Image, widthOfMin, heightOfMin, widthOfMax, heightOfMax int, filter imaging.ResampleFilter, fillColor color.Color, crop uint8, isError bool) (imgObj image.Image, isHandle bool, err error) {
	widthOfRaw := img.Bounds().Dx()
	heightOfRaw := img.Bounds().Dy()
	scale := 1.0
	if widthOfMax > 0 && widthOfRaw > widthOfMax {
		if isError {
			err = fmt.Errorf(`图片宽度不能大于:%d`, widthOfMax)
			return
		}
		scale = math.Min(scale, float64(widthOfMax)/float64(widthOfRaw))
	}
	if heightOfMax > 0 && heightOfRaw > heightOfMax {
		if isError {
			err = fmt.Errorf(`图片高度不能大于:%d`, heightOfMax)
			return
		}
		scale = math.Min(scale, float64(heightOfMax)/float64(heightOfRaw))
	}
	// 缩小:不做放大处理，直接补黑边
	// 未缩小:继续判断是否做放大处理
	if scale == 1.0 {
		if widthOfMin > 0 && widthOfRaw < widthOfMin {
			if isError {
				err = fmt.Errorf(`图片宽度不能小于:%d`, widthOfMin)
				return
			}
			scale = math.Max(scale, float64(widthOfMin)/float64(widthOfRaw))
		}
		if heightOfMin > 0 && heightOfRaw < heightOfMin {
			if isError {
				err = fmt.Errorf(`图片高度不能小于:%d`, heightOfMin)
				return
			}
			scale = math.Max(scale, float64(heightOfMin)/float64(heightOfRaw))
		}
		if scale > 1.0 { //放大时，还得考虑最大宽高限制
			if widthOfMax > 0 {
				scale = math.Min(scale, float64(widthOfMax)/float64(widthOfRaw))
			}
			if heightOfMax > 0 {
				scale = math.Min(scale, float64(heightOfMax)/float64(heightOfRaw))
			}
		}
	}
	imgObj = img
	widthOfCanvas := widthOfRaw
	heightOfCanvas := heightOfRaw
	if scale != 1.0 {
		isHandle = true
		widthOfNew := int(math.Round(float64(widthOfRaw) * scale))
		heightOfNew := int(math.Round(float64(heightOfRaw) * scale))
		imgObj = imaging.Resize(imgObj, widthOfNew, heightOfNew, filter)
		widthOfCanvas = widthOfNew
		heightOfCanvas = heightOfNew
	}
	isPaste := false
	if widthOfMin > 0 && widthOfCanvas < widthOfMin {
		widthOfCanvas = widthOfMin
		isPaste = true
	}
	if heightOfMin > 0 && heightOfCanvas < heightOfMin {
		heightOfCanvas = heightOfMin
		isPaste = true
	}
	if isPaste {
		isHandle = true
		switch crop {
		case 0: //边缘填充
			imgObj = imaging.PasteCenter(imaging.New(widthOfCanvas, heightOfCanvas, fillColor), imgObj)
		case 10: //居中裁剪
			imgObj = imaging.Fill(imgObj, widthOfCanvas, heightOfCanvas, imaging.Center, imaging.NearestNeighbor)
		}
	}
	return
}

type ImgOption struct {
	Width           int            `json:"width,omitempty"`
	Height          int            `json:"height,omitempty"`
	WidthOfMin      int            `json:"width_of_min,omitempty"`
	HeightOfMin     int            `json:"height_of_min,omitempty"`
	WidthOfMax      int            `json:"width_of_max,omitempty"`
	HeightOfMax     int            `json:"height_of_max,omitempty"`
	SizeOfMax       int            `json:"size_of_max,omitempty"`       //最大字节数
	RatioArr        []string       `json:"ratio_arr,omitempty"`         //宽高比:1:1, 3:4。比例正确时，不修改宽高
	EncodeFormatArr []string       `json:"encode_format_arr,omitempty"` //需要转换的格式:video/jpeg, image/webp
	TargetFormat    imaging.Format `json:"target_format,omitempty"`     //当EncodeFormatArr不为空，且需要格式转换时才有用，用于指定转换后的目标格式，默认:imaging.JPEG
	Crop            uint8          `json:"crop,omitempty"`              //裁剪方式:0边缘填充 10居中裁剪
	Compress        uint8          `json:"compress,omitempty"`          //压缩数值。范围0~5，大于0生效
	IsError         bool           `json:"is_error,omitempty"`          //报错:0否 1是
}

var (
	ImgQualityInit  = 100 //注意:imaging包默认是95，ImgQualityInit-ImgQualityStep必须小于95,否则imaging.Encode(buf, imgObj, format, opts...)会执行两次95配置
	ImgQualityStep  = 10
	ImgQualityLimit = 50
	ImgSigmaInit    = 0.0
	ImgSigmaStep    = 0.5
	ImgSigmaLimit   = 2.5
)

func ImgHandle(imgBytesOfRaw []byte, imgOption ImgOption) (imgBytes []byte, isHandle bool, err error) {
	imgBytes = imgBytesOfRaw
	imgType := http.DetectContentType(imgBytes[:min(512, len(imgBytes))])
	format, errTmp := imaging.FormatFromExtension(strings.Replace(imgType, `image/`, ``, 1))
	if errTmp != nil { //errors.Is(errTmp, imaging.ErrUnsupportedFormat)
		format = imaging.JPEG //imaging不支持的格式如（webp格式），默认转jpeg格式
	}
	isHandle = len(imgOption.EncodeFormatArr) > 0 && slices.Contains(imgOption.EncodeFormatArr, imgType)
	if isHandle {
		if imgOption.IsError {
			err = fmt.Errorf(`图片格式不支持:%s`, imgType)
			return
		}
		format = imgOption.TargetFormat
	} else if (imgOption.Width == 0 || imgOption.Height == 0) && imgOption.WidthOfMin == 0 && imgOption.HeightOfMin == 0 && imgOption.WidthOfMax == 0 && imgOption.HeightOfMax == 0 && imgOption.SizeOfMax == 0 && imgOption.Compress == 0 {
		return
	}
	imgObj, err := ImgDecode(imgBytes)
	if err != nil {
		return
	}
	var fillColor color.Color = color.White
	if format == imaging.PNG {
		fillColor = color.Transparent
	}
	if imgOption.Width > 0 && imgOption.Height > 0 && !(imgObj.Bounds().Dx() == imgOption.Width && imgObj.Bounds().Dy() == imgOption.Height) {
		if len(imgOption.RatioArr) == 0 {
			if !(imgObj.Bounds().Dx() == imgOption.Width && imgObj.Bounds().Dy() == imgOption.Height) {
				if imgOption.IsError {
					err = fmt.Errorf(`图片宽高不符合要求:宽%d,高%d`, imgOption.Width, imgOption.Height)
					return
				}
				isHandle = true
			}
		} else if !slices.Contains(imgOption.RatioArr, GetRatio(imgObj.Bounds().Dx(), imgObj.Bounds().Dy())) {
			if imgOption.IsError {
				err = fmt.Errorf(`图片宽高比不符合要求:%s`, gconv.String(imgOption.RatioArr))
				return
			}
			isHandle = true
		}
		if isHandle {
			switch imgOption.Crop {
			case 0: //边缘填充
				imgObj = imaging.PasteCenter(imaging.New(imgOption.Width, imgOption.Height, fillColor), ImgResize(imgObj, imgOption.Width, imgOption.Height, imaging.NearestNeighbor))
			case 10: //居中裁剪
				imgObj = imaging.Fill(imgObj, imgOption.Width, imgOption.Height, imaging.Center, imaging.NearestNeighbor)
			}
		}
	}
	if !(imgOption.WidthOfMin == 0 && imgOption.HeightOfMin == 0 && imgOption.WidthOfMax == 0 && imgOption.HeightOfMax == 0) {
		imgObjTmp, isHandleTmp, errTmp := ImgResizeFill(imgObj, imgOption.WidthOfMin, imgOption.HeightOfMin, imgOption.WidthOfMax, imgOption.HeightOfMax, imaging.NearestNeighbor, fillColor, imgOption.Crop, imgOption.IsError)
		if errTmp != nil {
			err = errTmp
			return
		}
		if isHandleTmp {
			imgObj = imgObjTmp
			isHandle = true
		}
	}
	quality := ImgQualityInit
	sigma := ImgSigmaInit
	var opts []imaging.EncodeOption
	if imgOption.Compress > 0 {
		switch format {
		case imaging.JPEG:
			quality -= ImgQualityStep * gconv.Int(imgOption.Compress)
			opts = []imaging.EncodeOption{imaging.JPEGQuality(quality)}
			isHandle = true
		// case imaging.PNG:
		// 	opts = []imaging.EncodeOption{imaging.PNGCompressionLevel(png.BestCompression)} //实测大小没变化
		// case imaging.GIF:
		// case imaging.TIFF:
		// case imaging.BMP:
		default: //统一使用:高斯模糊
			sigma += ImgSigmaStep * gconv.Float64(imgOption.Compress)
			imgObj = imaging.Blur(imgObj, sigma)
			isHandle = true
		}
	}
	if isHandle {
		// buf.Bytes()返回的字节后续还要使用。无法用连接池
		// buf := BytesBufferPoolGet()
		// defer BytesBufferPoolPut(buf)
		buf := bytes.NewBuffer(nil)
		err = imaging.Encode(buf, imgObj, format, opts...)
		if err != nil {
			return
		}
		imgBytes = buf.Bytes()
	}
	if imgOption.SizeOfMax > 0 && len(imgBytes) > imgOption.SizeOfMax {
		if imgOption.IsError {
			err = fmt.Errorf(`图片大小不符合要求:最大%d`, imgOption.SizeOfMax)
			return
		}
		isHandle = true
		imgObjRaw := imgObj
		buf := bytes.NewBuffer(nil)
		for len(imgBytes) > imgOption.SizeOfMax {
			switch format {
			case imaging.JPEG:
				quality -= ImgQualityStep
				if quality < ImgQualityLimit {
					err = fmt.Errorf(`图片压缩后大小不符合要求:最大%d,图片质量%d。继续压缩无意义，会变得模糊`, imgOption.SizeOfMax, quality)
					return
				}
				opts = []imaging.EncodeOption{imaging.JPEGQuality(quality)}
			// case imaging.PNG:
			// 	opts = []imaging.EncodeOption{imaging.PNGCompressionLevel(png.BestCompression)} //实测大小没变化
			// case imaging.GIF:
			// case imaging.TIFF:
			// case imaging.BMP:
			default: //统一使用:高斯模糊
				sigma += ImgSigmaStep
				if sigma > ImgSigmaLimit {
					err = fmt.Errorf(`图片压缩后大小不符合要求:最大%d,高斯模糊%f。继续压缩无意义，会变得模糊`, imgOption.SizeOfMax, sigma)
					return
				}
				imgObj = imaging.Blur(imgObjRaw, sigma)
			}
			buf.Reset()
			err = imaging.Encode(buf, imgObj, format, opts...)
			if err != nil {
				return
			}
			imgBytes = buf.Bytes()
		}
	}
	return
} */
