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

type GameMidletEventHandler struct {
    BasicEventHandler
}

var GameMidletEventHandler_GameKeyEventHandler *GameMidletEventHandler 


func NewGameMidletEventHandler() *GameMidletEventHandler {
javaObject := new(GameMidletEventHandler)
 return JavaInit_NewGameMidletEventHandler(javaObject, javaObject) }
func JavaInit_NewGameMidletEventHandler(this *GameMidletEventHandler, javaSelf any) *GameMidletEventHandler {
GameMidletEventHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    return this
}


func GameMidletEventHandler_GetInstance() *GameMidletEventHandler {
GameMidletEventHandler_EnsureInitialized()

        return (*GameMidletEventHandler_GameKeyEventHandler_Access())
}


// throws Exception
func (this *GameMidletEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        var gameMidletEventListener GameMidletEventListener = func() GameMidletEventListener { value := any(eventListenerInterface); if value == nil { var zero GameMidletEventListener; return zero }; return value.(GameMidletEventListener) }(); _ = gameMidletEventListener
        gameMidletEventListener.OnGameEnd(eventObject)
}

var GameMidletEventHandler_classInit JavaClassInit
func GameMidletEventHandler_EnsureInitialized() {
GameMidletEventHandler_classInit.Ensure(func() {
GameMidletEventHandler_GameKeyEventHandler = NewGameMidletEventHandler()
})
}
func GameMidletEventHandler_GameKeyEventHandler_Access() **GameMidletEventHandler { GameMidletEventHandler_EnsureInitialized(); return &GameMidletEventHandler_GameKeyEventHandler }
