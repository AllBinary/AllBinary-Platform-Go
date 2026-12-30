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

type UpKeyEventHandlerBase struct {
javaDesktopSelf any

    BasicEventHandler
    List IBasicArrayList
}

// The Java class UpKeyEventHandlerBase has subclasses so its variables are this interface
type IUpKeyEventHandlerBase interface {
    IBasicEventHandler
    UpKeyEventHandlerBase_() *UpKeyEventHandlerBase
    AddListener(playerGameInput IPlayerGameInput)
    RemoveAllListeners()
    RemoveListenerSingleThreaded(eventListenerInterface EventListenerInterface)
    RemoveListener(eventListenerInterface EventListenerInterface)
    FireEventForInteger(eventObject int)
    ProcessForInteger(eventObject int, eventListenerInterface EventListenerInterface)
    ToString() string
}

func (this *UpKeyEventHandlerBase) UpKeyEventHandlerBase_() *UpKeyEventHandlerBase {
    return this
}

var UpKeyEventHandlerBase_TOTAL_LISTENERS string = " Total PlayerGameInput Listeners: "
var UpKeyEventHandlerBase_LISTENER_LABEL string = " PlayerGameInput Listener: "

func (this *UpKeyEventHandlerBase) initFields() {
    this.List = NewBasicArrayListD()
}


func NewUpKeyEventHandlerBase() *UpKeyEventHandlerBase {
javaObject := new(UpKeyEventHandlerBase)
 return JavaInit_NewUpKeyEventHandlerBase(javaObject, javaObject) }
func JavaInit_NewUpKeyEventHandlerBase(this *UpKeyEventHandlerBase, javaSelf any) *UpKeyEventHandlerBase {
this.javaDesktopSelf = javaSelf

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    this.initFields()
    return this
}


func (this *UpKeyEventHandlerBase) AddListener(playerGameInput IPlayerGameInput) {
playerGameInput = JavaDesktopDynamic(playerGameInput)

        if !this.List.Contains(playerGameInput) {
            this.List.Add(playerGameInput)
        }
}


func (this *UpKeyEventHandlerBase) RemoveAllListeners() {
        this.List.Clear()
        this.BasicEventHandler.RemoveAllListeners()
}


func (this *UpKeyEventHandlerBase) RemoveListenerSingleThreaded(eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

        this.List.Remove(eventListenerInterface)
        this.BasicEventHandler.RemoveListenerSingleThreaded(eventListenerInterface)
}


// synchronized
func (this *UpKeyEventHandlerBase) RemoveListener(eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

        this.List.Remove(eventListenerInterface)
        this.BasicEventHandler.RemoveListener(eventListenerInterface)
}


// throws Exception
func (this *UpKeyEventHandlerBase) FireEventForInteger(eventObject int) {
        for index := int(this.List.Size()); Java_PreDecrement(&index) >= 0;  {
            if tryControl1 := func() (tryControl1 int) {
                defer func() {
                    if recovered := recover(); recovered != nil {
                        e := Java_ToError(recovered)
                        _ = e
                this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, EventStrings_GetInstance().FIRE_EVENT, e)
                    }
                }()
                var playerGameInput IPlayerGameInput = func() IPlayerGameInput { value := any(this.List.BasicArrayList_().ObjectArray[index]); if value == nil { var zero IPlayerGameInput; return zero }; return value.(IPlayerGameInput) }(); _ = playerGameInput
                playerGameInput.OnUpKeyEvent(eventObject)
                return
            }(); tryControl1 == 1 {
                return
            }
        }
        var index int = 0; _ = index
        var eventListenerInterface EventListenerInterface; _ = eventListenerInterface
        for index < this.EventListenerInterfaceList.Size() {
            if tryControl1 := func() (tryControl1 int) {
                defer func() {
                    if recovered := recover(); recovered != nil {
                        e := Java_ToError(recovered)
                        _ = e
                this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, EventStrings_GetInstance().FIRE_EVENT, e)
                    }
                }()
                eventListenerInterface = func() EventListenerInterface { value := any(this.EventListenerInterfaceList.Get(index)); if value == nil { var zero EventListenerInterface; return zero }; return value.(EventListenerInterface) }()
                this.ProcessForInteger(eventObject, eventListenerInterface)
                return
            }(); tryControl1 == 1 {
                return
            }
            index++
        }
}


// throws Exception
func (this *UpKeyEventHandlerBase) ProcessForInteger(eventObject int, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

        var upKeyEventListenerInterface UpKeyEventListenerInterface = func() UpKeyEventListenerInterface { value := any(eventListenerInterface); if value == nil { var zero UpKeyEventListenerInterface; return zero }; return value.(UpKeyEventListenerInterface) }(); _ = upKeyEventListenerInterface
        upKeyEventListenerInterface.OnUpKeyEvent(eventObject)
}


func (this *UpKeyEventHandlerBase) ToString() string {
        var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
        stringBuffer.Append(this.BasicEventHandler.ToString())
        stringBuffer.Append(UpKeyEventHandlerBase_TOTAL_LISTENERS)
        stringBuffer.Appendint(this.List.Size())
        for index := int(0); index < this.List.Size(); index++ {
            if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 string) {
                defer func() {
                    if recovered := recover(); recovered != nil {
                        e := Java_ToError(recovered)
                        _ = e
                this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.TOSTRING, e)
                    }
                }()
                var eventListenerInterface EventListenerInterface = func() EventListenerInterface { value := any(this.List.Get(index)); if value == nil { var zero EventListenerInterface; return zero }; return value.(EventListenerInterface) }(); _ = eventListenerInterface
                stringBuffer.Append(UpKeyEventHandlerBase_LISTENER_LABEL)
                stringBuffer.Append(JavaDesktopString(eventListenerInterface))
                return
            }(); tryControl1 == 1 {
                return tryResult1
            }
        }
        return JavaDesktopString(stringBuffer)
}

func (this *UpKeyEventHandlerBase) String() string {
    return this.ToString()
}


func (this *UpKeyEventHandlerBase) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *UpKeyEventHandlerBase) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
