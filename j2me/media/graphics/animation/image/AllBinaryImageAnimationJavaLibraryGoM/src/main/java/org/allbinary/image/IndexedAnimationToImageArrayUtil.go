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

type IndexedAnimationToImageArrayUtil struct {
}


func NewIndexedAnimationToImageArrayUtil() *IndexedAnimationToImageArrayUtil {
javaObject := new(IndexedAnimationToImageArrayUtil)
 return JavaInit_NewIndexedAnimationToImageArrayUtil(javaObject, javaObject) }
func JavaInit_NewIndexedAnimationToImageArrayUtil(this *IndexedAnimationToImageArrayUtil, javaSelf any) *IndexedAnimationToImageArrayUtil {
    
    return this
}


// throws Exception
func IndexedAnimationToImageArrayUtil_GetInstance(width int, height int, sequentialAnimationInterface IIndexedAnimation) []IImage {
sequentialAnimationInterface = JavaDesktopDynamic(sequentialAnimationInterface)

        var size int = sequentialAnimationInterface.GetAnimationSize(); _ = size
        var imageArray []IImage = make([]IImage, size); _ = imageArray
        for index := int(0); index < size; index++ {
            sequentialAnimationInterface.SetFrame(index)
            imageArray[index] = AnimationFrameToImageUtil_GetInstance().GetInstanceWH(width, height, sequentialAnimationInterface)
        }
        return imageArray
}
