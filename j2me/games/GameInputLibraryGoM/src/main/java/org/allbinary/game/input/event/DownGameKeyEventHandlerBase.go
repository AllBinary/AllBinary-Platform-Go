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

type DownGameKeyEventHandlerBase struct {
javaDesktopSelf any

    BasicEventHandler
    List IBasicArrayList
}

// The Java class DownGameKeyEventHandlerBase has subclasses so its variables are this interface
type IDownGameKeyEventHandlerBase interface {
    IBasicEventHandler
    DownGameKeyEventHandlerBase_() *DownGameKeyEventHandlerBase
    AddListener(playerGameInput IPlayerGameInput)
    RemoveAllListeners()
    RemoveListenerSingleThreaded(eventListenerInterface EventListenerInterface)
    RemoveListener(eventListenerInterface EventListenerInterface)
    FireEvent(eventObject IAllBinaryEventObject)
    Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface)
    ToString() string
}

func (this *DownGameKeyEventHandlerBase) DownGameKeyEventHandlerBase_() *DownGameKeyEventHandlerBase {
    return this
}

var DownGameKeyEventHandlerBase_TOTAL_LISTENERS string = " Total PlayerGameInput Listeners: "
var DownGameKeyEventHandlerBase_LISTENER_LABEL string = " PlayerGameInput Listener: "

func (this *DownGameKeyEventHandlerBase) initFields() {
    this.List = NewBasicArrayListD()
}


func NewDownGameKeyEventHandlerBase() *DownGameKeyEventHandlerBase {
javaObject := new(DownGameKeyEventHandlerBase)
 return JavaInit_NewDownGameKeyEventHandlerBase(javaObject, javaObject) }
func JavaInit_NewDownGameKeyEventHandlerBase(this *DownGameKeyEventHandlerBase, javaSelf any) *DownGameKeyEventHandlerBase {
this.javaDesktopSelf = javaSelf

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    this.initFields()
    return this
}


func (this *DownGameKeyEventHandlerBase) AddListener(playerGameInput IPlayerGameInput) {
playerGameInput = JavaDesktopDynamic(playerGameInput)

        if !this.List.Contains(playerGameInput) {
            this.List.Add(playerGameInput)
        }
}


func (this *DownGameKeyEventHandlerBase) RemoveAllListeners() {
        this.List.Clear()
        this.BasicEventHandler.RemoveAllListeners()
}


func (this *DownGameKeyEventHandlerBase) RemoveListenerSingleThreaded(eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

        this.List.Remove(eventListenerInterface)
        this.BasicEventHandler.RemoveListenerSingleThreaded(eventListenerInterface)
}


// synchronized
func (this *DownGameKeyEventHandlerBase) RemoveListener(eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

        this.List.Remove(eventListenerInterface)
        this.BasicEventHandler.RemoveListener(eventListenerInterface)
}


// throws Exception
func (this *DownGameKeyEventHandlerBase) FireEvent(eventObject IAllBinaryEventObject) {
eventObject = JavaDesktopDynamic(eventObject)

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
                playerGameInput.OnDownGameKeyEvent(func() *GameKeyEvent { value := any(eventObject); if value == nil { var zero *GameKeyEvent; return zero }; return value.(*GameKeyEvent) }())
                return
            }(); tryControl1 == 1 {
                return
            }
        }
        this.BasicEventHandler.FireEvent(eventObject)
}


// throws Exception
func (this *DownGameKeyEventHandlerBase) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        var downGameKeyEventListenerInterface DownGameKeyEventListenerInterface = func() DownGameKeyEventListenerInterface { value := any(eventListenerInterface); if value == nil { var zero DownGameKeyEventListenerInterface; return zero }; return value.(DownGameKeyEventListenerInterface) }(); _ = downGameKeyEventListenerInterface
        downGameKeyEventListenerInterface.OnDownGameKeyEvent(func() *GameKeyEvent { value := any(eventObject); if value == nil { var zero *GameKeyEvent; return zero }; return value.(*GameKeyEvent) }())
}


func (this *DownGameKeyEventHandlerBase) ToString() string {
        var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
        stringBuffer.Append(this.BasicEventHandler.ToString())
        stringBuffer.Append(DownGameKeyEventHandlerBase_TOTAL_LISTENERS)
        stringBuffer.Appendint(this.List.Size())
        var eventListenerInterface EventListenerInterface; _ = eventListenerInterface
        var size int = this.List.Size(); _ = size
        var index int = 0; _ = index
        for index < size {
            if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 string) {
                defer func() {
                    if recovered := recover(); recovered != nil {
                        e := Java_ToError(recovered)
                        _ = e
                this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.TOSTRING, e)
                    }
                }()
                eventListenerInterface = func() EventListenerInterface { value := any(this.List.Get(index)); if value == nil { var zero EventListenerInterface; return zero }; return value.(EventListenerInterface) }()
                stringBuffer.Append(DownGameKeyEventHandlerBase_LISTENER_LABEL)
                stringBuffer.Append(JavaDesktopString(eventListenerInterface))
                return
            }(); tryControl1 == 1 {
                return tryResult1
            }
            index++
        }
        return JavaDesktopString(stringBuffer)
}

func (this *DownGameKeyEventHandlerBase) String() string {
    return this.ToString()
}


func (this *DownGameKeyEventHandlerBase) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *DownGameKeyEventHandlerBase) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
