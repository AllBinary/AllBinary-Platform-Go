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

type DisposalUtil struct {
}

var DisposalUtil_Instance *DisposalUtil 

func NewDisposalUtil() *DisposalUtil {
javaObject := new(DisposalUtil)
 return JavaInit_NewDisposalUtil(javaObject, javaObject) }
func JavaInit_NewDisposalUtil(this *DisposalUtil, javaSelf any) *DisposalUtil {
DisposalUtil_EnsureInitialized()

    
    return this
}


func DisposalUtil_GetInstance() *DisposalUtil {
DisposalUtil_EnsureInitialized()

        return (*DisposalUtil_Instance_Access())
}


func (this *DisposalUtil) DisposeImage(image IImage) {
image = JavaDesktopDynamic(image)

}


func (this *DisposalUtil) DisposeResource(resource IEclipseResource) {
resource = JavaDesktopDynamic(resource)

        if !resource.IsDisposed() {
            resource.Dispose()
        }
}


var DisposalUtil_classInit JavaClassInit
func DisposalUtil_EnsureInitialized() {
DisposalUtil_classInit.Ensure(func() {
DisposalUtil_Instance = NewDisposalUtil()
})
}
func DisposalUtil_Instance_Access() **DisposalUtil { DisposalUtil_EnsureInitialized(); return &DisposalUtil_Instance }
