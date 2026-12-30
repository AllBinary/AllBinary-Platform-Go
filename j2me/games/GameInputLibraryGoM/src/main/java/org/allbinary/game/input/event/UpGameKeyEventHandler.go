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

type UpGameKeyEventHandler struct {
    UpGameKeyEventHandlerBase
    PlayerInputIdFactory *LocalPlayerInputIdFactory
}

var UpGameKeyEventHandler_Instance *UpGameKeyEventHandler 
var UpGameKeyEventHandler_InstanceArray []IUpGameKeyEventHandlerBase 

func (this *UpGameKeyEventHandler) initFields() {
    this.PlayerInputIdFactory = LocalPlayerInputIdFactory_GetInstance()
}


func UpGameKeyEventHandler_GetInstance() *UpGameKeyEventHandler {
UpGameKeyEventHandler_EnsureInitialized()

        return (*UpGameKeyEventHandler_Instance_Access())
}


func (this *UpGameKeyEventHandler) GetInstanceForDevice(deviceId int) IUpGameKeyEventHandlerBase {
        var playerInputId int = this.PlayerInputIdFactory.GetPlayerForDevice(deviceId); _ = playerInputId
        return (*UpGameKeyEventHandler_InstanceArray_Access())[playerInputId]
}


func (this *UpGameKeyEventHandler) GetInstanceForPlayer(playerInputId int) IUpGameKeyEventHandlerBase {
        return (*UpGameKeyEventHandler_InstanceArray_Access())[playerInputId]
}


func NewUpGameKeyEventHandler() *UpGameKeyEventHandler {
javaObject := new(UpGameKeyEventHandler)
 return JavaInit_NewUpGameKeyEventHandler(javaObject, javaObject) }
func JavaInit_NewUpGameKeyEventHandler(this *UpGameKeyEventHandler, javaSelf any) *UpGameKeyEventHandler {
UpGameKeyEventHandler_EnsureInitialized()

    
    JavaInit_NewUpGameKeyEventHandlerBase(&this.UpGameKeyEventHandlerBase, javaSelf)
    this.initFields()
    return this
}


func (this *UpGameKeyEventHandler) RemoveAllListeners() {
        this.UpGameKeyEventHandlerBase.RemoveAllListeners()
        for index := int(len((*UpGameKeyEventHandler_InstanceArray_Access())) - 1); index >= 0; index-- {
            (*UpGameKeyEventHandler_InstanceArray_Access())[index].RemoveAllListeners()
        }
}


func (this *UpGameKeyEventHandler) RemoveListenerSingleThreaded(eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

        this.UpGameKeyEventHandlerBase.RemoveListenerSingleThreaded(eventListenerInterface)
        for index := int(len((*UpGameKeyEventHandler_InstanceArray_Access())) - 1); index >= 0; index-- {
            (*UpGameKeyEventHandler_InstanceArray_Access())[index].RemoveListenerSingleThreaded(eventListenerInterface)
        }
}


func (this *UpGameKeyEventHandler) RemoveListener(eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

        this.UpGameKeyEventHandlerBase.RemoveListener(eventListenerInterface)
        for index := int(len((*UpGameKeyEventHandler_InstanceArray_Access())) - 1); index >= 0; index-- {
            (*UpGameKeyEventHandler_InstanceArray_Access())[index].RemoveListener(eventListenerInterface)
        }
}


var UpGameKeyEventHandler_classInit JavaClassInit
func UpGameKeyEventHandler_EnsureInitialized() {
UpGameKeyEventHandler_classInit.Ensure(func() {
UpGameKeyEventHandler_Instance = NewUpGameKeyEventHandler()
UpGameKeyEventHandler_InstanceArray = []IUpGameKeyEventHandlerBase{NewUpGameKeyEventHandlerBase(), NewUpGameKeyEventHandlerBase(), NewUpGameKeyEventHandlerBase(), NewUpGameKeyEventHandlerBase(), NewUpGameKeyEventHandlerBase(), NewUpGameKeyEventHandlerBase()}
})
}
func UpGameKeyEventHandler_Instance_Access() **UpGameKeyEventHandler { UpGameKeyEventHandler_EnsureInitialized(); return &UpGameKeyEventHandler_Instance }
func UpGameKeyEventHandler_InstanceArray_Access() *[]IUpGameKeyEventHandlerBase { UpGameKeyEventHandler_EnsureInitialized(); return &UpGameKeyEventHandler_InstanceArray }
