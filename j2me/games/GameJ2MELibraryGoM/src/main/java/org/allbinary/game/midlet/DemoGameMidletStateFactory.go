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

type DemoGameMidletStateFactory struct {
    NONE *DemoGameMidletState
    START_DEMO *DemoGameMidletState
    START_GAME *DemoGameMidletState
    START_INPUT_MAPPING *DemoGameMidletState
}

var DemoGameMidletStateFactory_STATE *DemoGameMidletStateFactory 

func (this *DemoGameMidletStateFactory) initFields() {
    this.NONE = NewDemoGameMidletState()
    this.START_DEMO = NewDemoGameMidletState()
    this.START_GAME = NewDemoGameMidletState()
    this.START_INPUT_MAPPING = NewDemoGameMidletState()
}


func NewDemoGameMidletStateFactory() *DemoGameMidletStateFactory {
javaObject := new(DemoGameMidletStateFactory)
 return JavaInit_NewDemoGameMidletStateFactory(javaObject, javaObject) }
func JavaInit_NewDemoGameMidletStateFactory(this *DemoGameMidletStateFactory, javaSelf any) *DemoGameMidletStateFactory {
DemoGameMidletStateFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func DemoGameMidletStateFactory_GetInstance() *DemoGameMidletStateFactory {
DemoGameMidletStateFactory_EnsureInitialized()

        return (*DemoGameMidletStateFactory_STATE_Access())
}

var DemoGameMidletStateFactory_classInit JavaClassInit
func DemoGameMidletStateFactory_EnsureInitialized() {
DemoGameMidletStateFactory_classInit.Ensure(func() {
DemoGameMidletStateFactory_STATE = NewDemoGameMidletStateFactory()
})
}
func DemoGameMidletStateFactory_STATE_Access() **DemoGameMidletStateFactory { DemoGameMidletStateFactory_EnsureInitialized(); return &DemoGameMidletStateFactory_STATE }
