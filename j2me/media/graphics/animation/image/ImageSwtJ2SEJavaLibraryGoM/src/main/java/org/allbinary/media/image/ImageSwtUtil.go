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

type ImageSwtUtil struct {
}

var ImageSwtUtil_Instance *ImageSwtUtil 

func NewImageSwtUtil() *ImageSwtUtil {
javaObject := new(ImageSwtUtil)
 return JavaInit_NewImageSwtUtil(javaObject, javaObject) }
func JavaInit_NewImageSwtUtil(this *ImageSwtUtil, javaSelf any) *ImageSwtUtil {
ImageSwtUtil_EnsureInitialized()

    
    return this
}


func ImageSwtUtil_GetInstance() *ImageSwtUtil {
ImageSwtUtil_EnsureInitialized()

        return (*ImageSwtUtil_Instance_Access())
}

var ImageSwtUtil_classInit JavaClassInit
func ImageSwtUtil_EnsureInitialized() {
ImageSwtUtil_classInit.Ensure(func() {
ImageSwtUtil_Instance = NewImageSwtUtil()
})
}
func ImageSwtUtil_Instance_Access() **ImageSwtUtil { ImageSwtUtil_EnsureInitialized(); return &ImageSwtUtil_Instance }
