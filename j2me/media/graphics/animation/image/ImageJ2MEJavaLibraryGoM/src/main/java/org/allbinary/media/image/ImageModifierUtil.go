/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2022 AllBinary 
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

type ImageModifierUtil struct {
}

var ImageModifierUtil_Instance *ImageModifierUtil 

func NewImageModifierUtil() *ImageModifierUtil {
javaObject := new(ImageModifierUtil)
 return JavaInit_NewImageModifierUtil(javaObject, javaObject) }
func JavaInit_NewImageModifierUtil(this *ImageModifierUtil, javaSelf any) *ImageModifierUtil {
ImageModifierUtil_EnsureInitialized()

    
    return this
}


func ImageModifierUtil_GetInstanceOrCreate() *ImageModifierUtil {
ImageModifierUtil_EnsureInitialized()

        return (*ImageModifierUtil_Instance_Access())
}


func (this *ImageModifierUtil) SetColor(unusedOriginalImage IImage, image IImage, imageIndex int, basicColor *BasicColor) {
unusedOriginalImage = JavaDesktopDynamic(unusedOriginalImage)

image = JavaDesktopDynamic(image)

}


func (this *ImageModifierUtil) ChangeColor(unusedOriginalImage IImage, image IImage, imageIndex int, basicColor *BasicColor) {
unusedOriginalImage = JavaDesktopDynamic(unusedOriginalImage)

image = JavaDesktopDynamic(image)

}


func (this *ImageModifierUtil) SetAlpha(originalImage IImage, image IImage, imageIndex int, alphaInt int) {
originalImage = JavaDesktopDynamic(originalImage)

image = JavaDesktopDynamic(image)

}


func (this *ImageModifierUtil) GetImageArray(originalImageArray []IImage) []IImage {
        return originalImageArray
}


func (this *ImageModifierUtil) HandleImage(imageArray []IImage, index int, image IImage) {
image = JavaDesktopDynamic(image)

}


func (this *ImageModifierUtil) Reset() {
}


var ImageModifierUtil_classInit JavaClassInit
func ImageModifierUtil_EnsureInitialized() {
ImageModifierUtil_classInit.Ensure(func() {
ImageModifierUtil_Instance = NewImageModifierUtil()
})
}
func ImageModifierUtil_Instance_Access() **ImageModifierUtil { ImageModifierUtil_EnsureInitialized(); return &ImageModifierUtil_Instance }
