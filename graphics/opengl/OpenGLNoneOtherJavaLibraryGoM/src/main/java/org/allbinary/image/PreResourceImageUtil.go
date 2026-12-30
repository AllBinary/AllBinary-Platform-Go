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

type PreResourceImageUtil struct {
}

var PreResourceImageUtil_Instance *PreResourceImageUtil 

func NewPreResourceImageUtil() *PreResourceImageUtil {
javaObject := new(PreResourceImageUtil)
 return JavaInit_NewPreResourceImageUtil(javaObject, javaObject) }
func JavaInit_NewPreResourceImageUtil(this *PreResourceImageUtil, javaSelf any) *PreResourceImageUtil {
PreResourceImageUtil_EnsureInitialized()

    
    return this
}


func PreResourceImageUtil_GetInstance() *PreResourceImageUtil {
PreResourceImageUtil_EnsureInitialized()

        return (*PreResourceImageUtil_Instance_Access())
}


func (this *PreResourceImageUtil) Encapsulate(image IImage) IImage {
image = JavaDesktopDynamic(image)

        return image
}


func (this *PreResourceImageUtil) UpdateGL(gl GL, image IImage) {
gl = JavaDesktopDynamic(gl)

image = JavaDesktopDynamic(image)

}


func (this *PreResourceImageUtil) Update(graphics IGraphics, image IImage) {
graphics = JavaDesktopDynamic(graphics)

image = JavaDesktopDynamic(image)

}


var PreResourceImageUtil_classInit JavaClassInit
func PreResourceImageUtil_EnsureInitialized() {
PreResourceImageUtil_classInit.Ensure(func() {
PreResourceImageUtil_Instance = NewPreResourceImageUtil()
})
}
func PreResourceImageUtil_Instance_Access() **PreResourceImageUtil { PreResourceImageUtil_EnsureInitialized(); return &PreResourceImageUtil_Instance }
