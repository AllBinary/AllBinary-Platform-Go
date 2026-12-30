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

type DemoLimitedCommandTextItemArrayFactory struct {
    CommandTextItemArrayFactory *CommandTextItemArrayFactory
}

var DemoLimitedCommandTextItemArrayFactory_Instance *DemoLimitedCommandTextItemArrayFactory 

func (this *DemoLimitedCommandTextItemArrayFactory) initFields() {
    this.CommandTextItemArrayFactory = NewCommandTextItemArrayFactory(NewLimitCommandsVisitor())
}

func NewDemoLimitedCommandTextItemArrayFactory() *DemoLimitedCommandTextItemArrayFactory {
javaObject := new(DemoLimitedCommandTextItemArrayFactory)
 return JavaInit_NewDemoLimitedCommandTextItemArrayFactory(javaObject, javaObject) }
func JavaInit_NewDemoLimitedCommandTextItemArrayFactory(this *DemoLimitedCommandTextItemArrayFactory, javaSelf any) *DemoLimitedCommandTextItemArrayFactory {
DemoLimitedCommandTextItemArrayFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func DemoLimitedCommandTextItemArrayFactory_GetInstance() *DemoLimitedCommandTextItemArrayFactory {
DemoLimitedCommandTextItemArrayFactory_EnsureInitialized()

        return (*DemoLimitedCommandTextItemArrayFactory_Instance_Access())
}


func (this *DemoLimitedCommandTextItemArrayFactory) GetCommandTextItemArrayFactory() *CommandTextItemArrayFactory {
        return this.CommandTextItemArrayFactory
}

var DemoLimitedCommandTextItemArrayFactory_classInit JavaClassInit
func DemoLimitedCommandTextItemArrayFactory_EnsureInitialized() {
DemoLimitedCommandTextItemArrayFactory_classInit.Ensure(func() {
DemoLimitedCommandTextItemArrayFactory_Instance = NewDemoLimitedCommandTextItemArrayFactory()
})
}
func DemoLimitedCommandTextItemArrayFactory_Instance_Access() **DemoLimitedCommandTextItemArrayFactory { DemoLimitedCommandTextItemArrayFactory_EnsureInitialized(); return &DemoLimitedCommandTextItemArrayFactory_Instance }
