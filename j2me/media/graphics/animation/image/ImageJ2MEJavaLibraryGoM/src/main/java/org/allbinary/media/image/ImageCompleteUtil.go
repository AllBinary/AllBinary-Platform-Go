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

type ImageCompleteUtil struct {
}

// The Java class ImageCompleteUtil has subclasses so its variables are this interface
type IImageCompleteUtil interface {
    ImageCompleteUtil_() *ImageCompleteUtil
    WaitForImage(image IImage, name string)
}

func (this *ImageCompleteUtil) ImageCompleteUtil_() *ImageCompleteUtil {
    return this
}

var ImageCompleteUtil_Instance IImageCompleteUtil 

func NewImageCompleteUtil() *ImageCompleteUtil {
javaObject := new(ImageCompleteUtil)
 return JavaInit_NewImageCompleteUtil(javaObject, javaObject) }
func JavaInit_NewImageCompleteUtil(this *ImageCompleteUtil, javaSelf any) *ImageCompleteUtil {
ImageCompleteUtil_EnsureInitialized()

    
    return this
}


func ImageCompleteUtil_GetInstance() IImageCompleteUtil {
ImageCompleteUtil_EnsureInitialized()

        return (*ImageCompleteUtil_Instance_Access())
}


// throws Exception
func (this *ImageCompleteUtil) WaitForImage(image IImage, name string) {
image = JavaDesktopDynamic(image)

}


var ImageCompleteUtil_classInit JavaClassInit
func ImageCompleteUtil_EnsureInitialized() {
ImageCompleteUtil_classInit.Ensure(func() {
ImageCompleteUtil_Instance = NewImageCompleteUtil()
})
}
func ImageCompleteUtil_Instance_Access() *IImageCompleteUtil { ImageCompleteUtil_EnsureInitialized(); return &ImageCompleteUtil_Instance }
