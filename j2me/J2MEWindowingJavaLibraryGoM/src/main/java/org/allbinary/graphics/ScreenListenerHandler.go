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

type ScreenListenerHandler struct {
    ScreenListenerInterface ScreenListenerInterface
}

var ScreenListenerHandler_Instance *ScreenListenerHandler 

func (this *ScreenListenerHandler) initFields() {
    this.ScreenListenerInterface = NewScreenEmptyListener()
}

func NewScreenListenerHandler() *ScreenListenerHandler {
javaObject := new(ScreenListenerHandler)
 return JavaInit_NewScreenListenerHandler(javaObject, javaObject) }
func JavaInit_NewScreenListenerHandler(this *ScreenListenerHandler, javaSelf any) *ScreenListenerHandler {
ScreenListenerHandler_EnsureInitialized()

    
    this.initFields()
    return this
}


func ScreenListenerHandler_GetInstance() *ScreenListenerHandler {
ScreenListenerHandler_EnsureInitialized()

        return (*ScreenListenerHandler_Instance_Access())
}


func (this *ScreenListenerHandler) SetListener(screenListenerInterface ScreenListenerInterface) {
screenListenerInterface = JavaDesktopDynamic(screenListenerInterface)

        this.ScreenListenerInterface = screenListenerInterface
}


func (this *ScreenListenerHandler) FireWithState(isFullScreen bool) {
        this.ScreenListenerInterface.OnFullScreen(isFullScreen)
}


func (this *ScreenListenerHandler) Fire() {
        this.ScreenListenerInterface.OnFullScreenDisplay()
}


var ScreenListenerHandler_classInit JavaClassInit
func ScreenListenerHandler_EnsureInitialized() {
ScreenListenerHandler_classInit.Ensure(func() {
ScreenListenerHandler_Instance = NewScreenListenerHandler()
})
}
func ScreenListenerHandler_Instance_Access() **ScreenListenerHandler { ScreenListenerHandler_EnsureInitialized(); return &ScreenListenerHandler_Instance }
