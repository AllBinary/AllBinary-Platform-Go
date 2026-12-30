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

type DownKeyEventHandler struct {
    DownKeyEventHandlerBase
    PlayerInputIdFactory *LocalPlayerInputIdFactory
}

var DownKeyEventHandler_Instance *DownKeyEventHandler 
var DownKeyEventHandler_InstanceArray []IDownKeyEventHandlerBase 

func (this *DownKeyEventHandler) initFields() {
    this.PlayerInputIdFactory = LocalPlayerInputIdFactory_GetInstance()
}


func DownKeyEventHandler_GetInstance() *DownKeyEventHandler {
DownKeyEventHandler_EnsureInitialized()

        return (*DownKeyEventHandler_Instance_Access())
}


func (this *DownKeyEventHandler) GetInstanceForDevice(deviceId int) IDownKeyEventHandlerBase {
        var playerInputId int = this.PlayerInputIdFactory.GetPlayerForDevice(deviceId); _ = playerInputId
        return (*DownKeyEventHandler_InstanceArray_Access())[playerInputId]
}


func (this *DownKeyEventHandler) GetInstanceForPlayer(playerInputId int) IDownKeyEventHandlerBase {
        return (*DownKeyEventHandler_InstanceArray_Access())[playerInputId]
}


func NewDownKeyEventHandler() *DownKeyEventHandler {
javaObject := new(DownKeyEventHandler)
 return JavaInit_NewDownKeyEventHandler(javaObject, javaObject) }
func JavaInit_NewDownKeyEventHandler(this *DownKeyEventHandler, javaSelf any) *DownKeyEventHandler {
DownKeyEventHandler_EnsureInitialized()

    
    JavaInit_NewDownKeyEventHandlerBase(&this.DownKeyEventHandlerBase, javaSelf)
    this.initFields()
    return this
}


func (this *DownKeyEventHandler) RemoveAllListeners() {
        this.DownKeyEventHandlerBase.RemoveAllListeners()
        for index := int(len((*DownKeyEventHandler_InstanceArray_Access())) - 1); index >= 0; index-- {
            (*DownKeyEventHandler_InstanceArray_Access())[index].RemoveAllListeners()
        }
}


func (this *DownKeyEventHandler) RemoveListenerSingleThreaded(eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

        this.DownKeyEventHandlerBase.RemoveListenerSingleThreaded(eventListenerInterface)
        for index := int(len((*DownKeyEventHandler_InstanceArray_Access())) - 1); index >= 0; index-- {
            (*DownKeyEventHandler_InstanceArray_Access())[index].RemoveListenerSingleThreaded(eventListenerInterface)
        }
}


// synchronized
func (this *DownKeyEventHandler) RemoveListener(eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

        this.DownKeyEventHandlerBase.RemoveListener(eventListenerInterface)
        for index := int(len((*DownKeyEventHandler_InstanceArray_Access())) - 1); index >= 0; index-- {
            (*DownKeyEventHandler_InstanceArray_Access())[index].RemoveListener(eventListenerInterface)
        }
}


var DownKeyEventHandler_classInit JavaClassInit
func DownKeyEventHandler_EnsureInitialized() {
DownKeyEventHandler_classInit.Ensure(func() {
DownKeyEventHandler_Instance = NewDownKeyEventHandler()
DownKeyEventHandler_InstanceArray = []IDownKeyEventHandlerBase{NewDownKeyEventHandlerBase(), NewDownKeyEventHandlerBase(), NewDownKeyEventHandlerBase(), NewDownKeyEventHandlerBase(), NewDownKeyEventHandlerBase(), NewDownKeyEventHandlerBase()}
})
}
func DownKeyEventHandler_Instance_Access() **DownKeyEventHandler { DownKeyEventHandler_EnsureInitialized(); return &DownKeyEventHandler_Instance }
func DownKeyEventHandler_InstanceArray_Access() *[]IDownKeyEventHandlerBase { DownKeyEventHandler_EnsureInitialized(); return &DownKeyEventHandler_InstanceArray }
