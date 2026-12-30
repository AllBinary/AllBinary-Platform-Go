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

type ResizableListenerHandler struct {
}

var ResizableListenerHandler_Instance *ResizableListenerHandler 

func NewResizableListenerHandler() *ResizableListenerHandler {
javaObject := new(ResizableListenerHandler)
 return JavaInit_NewResizableListenerHandler(javaObject, javaObject) }
func JavaInit_NewResizableListenerHandler(this *ResizableListenerHandler, javaSelf any) *ResizableListenerHandler {
ResizableListenerHandler_EnsureInitialized()

    
    return this
}


func ResizableListenerHandler_GetInstance() *ResizableListenerHandler {
ResizableListenerHandler_EnsureInitialized()

        return (*ResizableListenerHandler_Instance_Access())
}


func (this *ResizableListenerHandler) SetListener(resizableListenerInterface ResizableListenerInterface) {
resizableListenerInterface = JavaDesktopDynamic(resizableListenerInterface)

}


func (this *ResizableListenerHandler) Fire(isFullScreen bool) {
}


// throws Exception
// synchronized
func (this *ResizableListenerHandler) FireEvent(value bool) {
}


var ResizableListenerHandler_classInit JavaClassInit
func ResizableListenerHandler_EnsureInitialized() {
ResizableListenerHandler_classInit.Ensure(func() {
ResizableListenerHandler_Instance = NewResizableListenerHandler()
})
}
func ResizableListenerHandler_Instance_Access() **ResizableListenerHandler { ResizableListenerHandler_EnsureInitialized(); return &ResizableListenerHandler_Instance }
