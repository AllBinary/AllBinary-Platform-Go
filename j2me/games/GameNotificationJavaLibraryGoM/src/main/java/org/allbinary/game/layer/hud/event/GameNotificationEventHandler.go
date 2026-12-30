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

type GameNotificationEventHandler struct {
    BasicEventHandler
    Enabled bool
}

var GameNotificationEventHandler_Instance *GameNotificationEventHandler 

func (this *GameNotificationEventHandler) initFields() {
    this.Enabled = true
}


func NewGameNotificationEventHandler() *GameNotificationEventHandler {
javaObject := new(GameNotificationEventHandler)
 return JavaInit_NewGameNotificationEventHandler(javaObject, javaObject) }
func JavaInit_NewGameNotificationEventHandler(this *GameNotificationEventHandler, javaSelf any) *GameNotificationEventHandler {
GameNotificationEventHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    this.initFields()
    return this
}


func (this *GameNotificationEventHandler) RemoveAllListeners() {
        { // synchronized (this.LockObject)
            var eventListenerInterface EventListenerInterface = (*NullEventListener_NULL_EVENT_LISTENER_Access()); _ = eventListenerInterface
            var list IBasicArrayList = this.EventListenerInterfaceList; _ = list
            if list.Size() > 0 {
                eventListenerInterface = func() EventListenerInterface { value := any(list.BasicArrayList_().ObjectArray[0]); if value == nil { var zero EventListenerInterface; return zero }; return value.(EventListenerInterface) }()
            }
            this.BasicEventHandler.RemoveAllListeners()
            if eventListenerInterface != (*NullEventListener_NULL_EVENT_LISTENER_Access()) {
                this.AddListenerInterface(eventListenerInterface)
            }
        }
}


func GameNotificationEventHandler_GetInstance() *GameNotificationEventHandler {
GameNotificationEventHandler_EnsureInitialized()

        return (*GameNotificationEventHandler_Instance_Access())
}


// throws Exception
func (this *GameNotificationEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        if !this.Enabled {
            return
        }
        var gameNotificationListenerInterface GameNotificationListenerInterface = func() GameNotificationListenerInterface { value := any(eventListenerInterface); if value == nil { var zero GameNotificationListenerInterface; return zero }; return value.(GameNotificationListenerInterface) }(); _ = gameNotificationListenerInterface
        gameNotificationListenerInterface.OnGameNotificationEvent(func() *GameNotificationEvent { value := any(eventObject); if value == nil { var zero *GameNotificationEvent; return zero }; return value.(*GameNotificationEvent) }())
}

var GameNotificationEventHandler_classInit JavaClassInit
func GameNotificationEventHandler_EnsureInitialized() {
GameNotificationEventHandler_classInit.Ensure(func() {
GameNotificationEventHandler_Instance = NewGameNotificationEventHandler()
})
}
func GameNotificationEventHandler_Instance_Access() **GameNotificationEventHandler { GameNotificationEventHandler_EnsureInitialized(); return &GameNotificationEventHandler_Instance }
