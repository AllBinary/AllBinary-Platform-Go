/*
 *
 * AllBinary Open License Version 1
 * Copyright (c) 2023 AllBinary
 * 
 * By agreeing to this license you and any business entity you represent are
 * legally bound to the AllBinary Open License Version 1 legal agreement.
 * 
 * You may obtain the AllBinary Open License Version 1 legal agreement from
 * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
 * 
 * Created By: Travis Berthelot
 *   
 */
// Generated Code Do Not Modify

package allbinary

import (
    "errors"
    "fmt"
    "math"
    "math/rand"
    "os"
    "reflect"
    "runtime"
    "strconv"
    "strings"
    "time"
    "unicode"
)

var _ = errors.New
var _ = fmt.Sprint
var _ = math.Abs
var _ = rand.Float64
var _ = os.Exit
var _ = reflect.TypeOf
var _ = runtime.GC
var _ = strconv.Itoa
var _ = strings.Contains
var _ = time.Now
var _ = unicode.IsDigit

type ImageJ2MEScaleUtil struct {
    LogUtil *LogUtil
}

var ImageJ2MEScaleUtil_Instance *ImageJ2MEScaleUtil = NewImageJ2MEScaleUtil()

func (this *ImageJ2MEScaleUtil) initFields() {
    this.LogUtil = LogUtil_GetInstance()
}


func ImageJ2MEScaleUtil_GetInstance() *ImageJ2MEScaleUtil {
        return ImageJ2MEScaleUtil_Instance
}


func NewImageJ2MEScaleUtil() *ImageJ2MEScaleUtil {
    this := &ImageJ2MEScaleUtil{}
    this.initFields()
    return this
}


// throws Exception
func (this *ImageJ2MEScaleUtil) ScaleArray(images []IImage, width int, height int) []IImage {
        var scaledImages []IImage = make([]IImage, len(images)); _ = scaledImages
        for index := int(len(images)); Java_PreDecrement(&index) >= 0;  {
            scaledImages[index] = this.Scale(images[index], width, height)
        }
        return scaledImages
}


// throws Exception
func (this *ImageJ2MEScaleUtil) Scale(image IImage, width int, height int) IImage {
        var originalPlayNImage ICoreImage = nil; _ = originalPlayNImage
        if image.IsMutable() {
            var originalHTMLImage *PlaynMutableImage = func() *PlaynMutableImage { value := any(image); if value == nil { var zero *PlaynMutableImage; return zero }; return value.(*PlaynMutableImage) }(); _ = originalHTMLImage
            originalPlayNImage = func() ICoreImage { value := any(originalHTMLImage.GetImage()); if value == nil { var zero ICoreImage; return zero }; return value.(ICoreImage) }()
        } else {
            var originalHTMLImage *PlaynImmutableImage = func() *PlaynImmutableImage { value := any(image); if value == nil { var zero *PlaynImmutableImage; return zero }; return value.(*PlaynImmutableImage) }(); _ = originalHTMLImage
            originalPlayNImage = func() ICoreImage { value := any(originalHTMLImage.GetImage()); if value == nil { var zero ICoreImage; return zero }; return value.(ICoreImage) }()
        }
        var scaledImage IImage = Image_CreateImageWH(width, height); _ = scaledImage
        var htmlImage *PlaynMutableImage = func() *PlaynMutableImage { value := any(scaledImage); if value == nil { var zero *PlaynMutableImage; return zero }; return value.(*PlaynMutableImage) }(); _ = htmlImage
        var scaledPlayNImage IImageImpl = func() IImageImpl { value := any(htmlImage.GetImage()); if value == nil { var zero IImageImpl; return zero }; return value.(IImageImpl) }(); _ = scaledPlayNImage
        var canvas ICanvas = (func() *HtmlGraphics { value := any(PlayN_GetInstance().Graphics()); if value == nil { var zero *HtmlGraphics; return zero }; return value.(*HtmlGraphics) }()).Get(func() *HtmlImage { value := any(scaledPlayNImage); if value == nil { var zero *HtmlImage; return zero }; return value.(*HtmlImage) }()); _ = canvas
        canvas.DrawScale(originalPlayNImage, 0, 0, scaledImage.GetWidth(), scaledImage.GetHeight(), 0, 0, image.GetWidth(), image.GetHeight())
        return scaledImage
}

