/*
 *
 * AllBinary Open License Version 1
 * Copyright (c) 2011 AllBinary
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

type ImageRotationUtil struct {
    Anchor int
}

var ImageRotationUtil_Instance *ImageRotationUtil 

func (this *ImageRotationUtil) initFields() {
    this.Anchor = (*Anchor_TOP_LEFT_Access())
}


func ImageRotationUtil_GetInstance() *ImageRotationUtil {
ImageRotationUtil_EnsureInitialized()

        return (*ImageRotationUtil_Instance_Access())
}


func NewImageRotationUtil() *ImageRotationUtil {
javaObject := new(ImageRotationUtil)
 return JavaInit_NewImageRotationUtil(javaObject, javaObject) }
func JavaInit_NewImageRotationUtil(this *ImageRotationUtil, javaSelf any) *ImageRotationUtil {
ImageRotationUtil_EnsureInitialized()

    
    this.initFields()
    return this
}


// throws Exception
func (this *ImageRotationUtil) CreateRotatedImage(originalImage IImage, rotationInDegrees int) IImage {
originalImage = JavaDesktopDynamic(originalImage)

        return originalImage
}


var ImageRotationUtil_classInit JavaClassInit
func ImageRotationUtil_EnsureInitialized() {
ImageRotationUtil_classInit.Ensure(func() {
ImageRotationUtil_Instance = NewImageRotationUtil()
})
}
func ImageRotationUtil_Instance_Access() **ImageRotationUtil { ImageRotationUtil_EnsureInitialized(); return &ImageRotationUtil_Instance }
