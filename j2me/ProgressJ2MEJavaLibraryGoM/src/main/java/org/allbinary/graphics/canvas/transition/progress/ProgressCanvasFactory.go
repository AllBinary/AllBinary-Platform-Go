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

type ProgressCanvasFactory struct {
}

var ProgressCanvasFactory_PROGRESS_FORM_SCREEN any 

func NewProgressCanvasFactory() *ProgressCanvasFactory {
javaObject := new(ProgressCanvasFactory)
 return JavaInit_NewProgressCanvasFactory(javaObject, javaObject) }
func JavaInit_NewProgressCanvasFactory(this *ProgressCanvasFactory, javaSelf any) *ProgressCanvasFactory {
ProgressCanvasFactory_EnsureInitialized()

    
    return this
}


func ProgressCanvasFactory_GetInstance() IProgressCanvas {
ProgressCanvasFactory_EnsureInitialized()

        if (*ProgressCanvasFactory_PROGRESS_FORM_SCREEN_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*ProgressCanvasFactory_PROGRESS_FORM_SCREEN_Access()) = NewProgressCanvas(StringUtil_GetInstance().EMPTY_STRING, BasicColorFactory_GetInstance().BLACK, BasicColorFactory_GetInstance().WHITE)
        }
        return func() IProgressCanvas { value := any((*ProgressCanvasFactory_PROGRESS_FORM_SCREEN_Access())); if value == nil { var zero IProgressCanvas; return zero }; return value.(IProgressCanvas) }()
}


func ProgressCanvasFactory_GetLazyInstance() PaintableInterface {
ProgressCanvasFactory_EnsureInitialized()

        return NullPaintable_GetInstance()
}


var ProgressCanvasFactory_classInit JavaClassInit
func ProgressCanvasFactory_EnsureInitialized() {
ProgressCanvasFactory_classInit.Ensure(func() {
ProgressCanvasFactory_PROGRESS_FORM_SCREEN = NullUtil_GetInstance().NULL_OBJECT
})
}
func ProgressCanvasFactory_PROGRESS_FORM_SCREEN_Access() *any { ProgressCanvasFactory_EnsureInitialized(); return &ProgressCanvasFactory_PROGRESS_FORM_SCREEN }
