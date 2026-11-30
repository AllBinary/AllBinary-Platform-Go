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

var DisposalUtil_Instance *DisposalUtil = NewDisposalUtil()

func (this *DisposalUtil) initFields() {
    this.CommonStrings = CommonStrings_GetInstance()
}

func NewDisposalUtil() *DisposalUtil {
    this := &DisposalUtil{}
    this.initFields()
    return this
}


func DisposalUtil_GetInstance() *DisposalUtil {
        return DisposalUtil_Instance
}


func (this *DisposalUtil) DisposeImage(image IImage) {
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
        if !resource.IsDisposed() {
            fmt.Println(this.CommonStrings.CLOSE)
            resource.Dispose()
        }
}

