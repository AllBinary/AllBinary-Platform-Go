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
    CommonStrings *CommonStrings
}

var DisposalUtil_Instance *DisposalUtil 

func (this *DisposalUtil) initFields() {
    this.CommonStrings = CommonStrings_GetInstance()
}

func NewDisposalUtil() *DisposalUtil {
javaObject := new(DisposalUtil)
 return JavaInit_NewDisposalUtil(javaObject, javaObject) }
func JavaInit_NewDisposalUtil(this *DisposalUtil, javaSelf any) *DisposalUtil {
DisposalUtil_EnsureInitialized()

    
    this.initFields()
    return this
}


func DisposalUtil_GetInstance() *DisposalUtil {
DisposalUtil_EnsureInitialized()

        return (*DisposalUtil_Instance_Access())
}


func (this *DisposalUtil) DisposeImage(image IImage) {
image = JavaDesktopDynamic(image)

        if image == nil {
            return
        }
        if image.IsMutable() {
            var mutableImage *SwtMutableImage = func() *SwtMutableImage { value := any(image); if value == nil { var zero *SwtMutableImage; return zero }; return value.(*SwtMutableImage) }(); _ = mutableImage
            this.DisposeResource(func() IEclipseResource { value := any(mutableImage.GetImage()); if value == nil { var zero IEclipseResource; return zero }; return value.(IEclipseResource) }())
        } else {
        }
}


func (this *DisposalUtil) DisposeResource(resource IEclipseResource) {
resource = JavaDesktopDynamic(resource)

        if !resource.IsDisposed() {
            fmt.Println(this.CommonStrings.CLOSE)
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
