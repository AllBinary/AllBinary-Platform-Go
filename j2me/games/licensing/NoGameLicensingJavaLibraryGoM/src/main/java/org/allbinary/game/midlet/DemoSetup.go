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

type DemoSetup struct {
}

// The Java class DemoSetup has subclasses so its variables are this interface
type IDemoSetup interface {
    DemoSetup_() *DemoSetup
    Init(gameMidlet IGameMidlet)
}

func (this *DemoSetup) DemoSetup_() *DemoSetup {
    return this
}


func NewDemoSetup() *DemoSetup {
javaObject := new(DemoSetup)
 return JavaInit_NewDemoSetup(javaObject, javaObject) }
func JavaInit_NewDemoSetup(this *DemoSetup, javaSelf any) *DemoSetup {
    
    return this
}


func (this *DemoSetup) Init(gameMidlet IGameMidlet) {
gameMidlet = JavaDesktopDynamic(gameMidlet)

}
