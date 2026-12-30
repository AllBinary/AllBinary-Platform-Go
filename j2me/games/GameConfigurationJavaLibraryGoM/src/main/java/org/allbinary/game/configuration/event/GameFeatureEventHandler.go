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

type GameFeatureEventHandler struct {
    BasicEventHandler
}

var GameFeatureEventHandler_GameKeyEventHandler *GameFeatureEventHandler 


func NewGameFeatureEventHandler() *GameFeatureEventHandler {
javaObject := new(GameFeatureEventHandler)
 return JavaInit_NewGameFeatureEventHandler(javaObject, javaObject) }
func JavaInit_NewGameFeatureEventHandler(this *GameFeatureEventHandler, javaSelf any) *GameFeatureEventHandler {
GameFeatureEventHandler_EnsureInitialized()

    
    JavaInit_NewBasicEventHandler(&this.BasicEventHandler, javaSelf)
    return this
}


func GameFeatureEventHandler_GetInstance() *GameFeatureEventHandler {
GameFeatureEventHandler_EnsureInitialized()

        return (*GameFeatureEventHandler_GameKeyEventHandler_Access())
}


// throws Exception
func (this *GameFeatureEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
eventListenerInterface = JavaDesktopDynamic(eventListenerInterface)

eventObject = JavaDesktopDynamic(eventObject)

        var gameFeatureListenerInterface GameFeatureListenerInterface = (func() GameFeatureListenerInterface { value := any(eventListenerInterface); if value == nil { var zero GameFeatureListenerInterface; return zero }; return value.(GameFeatureListenerInterface) }()); _ = gameFeatureListenerInterface
        gameFeatureListenerInterface.OnGameFeatureChange(func() *GameFeatureEvent { value := any(eventObject); if value == nil { var zero *GameFeatureEvent; return zero }; return value.(*GameFeatureEvent) }())
}


var GameFeatureEventHandler_classInit JavaClassInit
func GameFeatureEventHandler_EnsureInitialized() {
GameFeatureEventHandler_classInit.Ensure(func() {
GameFeatureEventHandler_GameKeyEventHandler = NewGameFeatureEventHandler()
})
}
func GameFeatureEventHandler_GameKeyEventHandler_Access() **GameFeatureEventHandler { GameFeatureEventHandler_EnsureInitialized(); return &GameFeatureEventHandler_GameKeyEventHandler }
