/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2003 AllBinary 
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

type CapitalEventHandlerFactory struct {
}

var CapitalEventHandlerFactory_CapitalEventHandlerArray []*CapitalEventHandler 

func NewCapitalEventHandlerFactory() *CapitalEventHandlerFactory {
javaObject := new(CapitalEventHandlerFactory)
 return JavaInit_NewCapitalEventHandlerFactory(javaObject, javaObject) }
func JavaInit_NewCapitalEventHandlerFactory(this *CapitalEventHandlerFactory, javaSelf any) *CapitalEventHandlerFactory {
CapitalEventHandlerFactory_EnsureInitialized()

    
    return this
}




var CapitalEventHandlerFactory_StaticBlock1Done bool

func CapitalEventHandlerFactory_StaticBlock1() {
    if CapitalEventHandlerFactory_StaticBlock1Done { return }
    CapitalEventHandlerFactory_StaticBlock1Done = true
        for index := int(len((*CapitalEventHandlerFactory_CapitalEventHandlerArray_Access())) - 1); index >= 0; index-- {
            (*CapitalEventHandlerFactory_CapitalEventHandlerArray_Access())[index] = NewCapitalEventHandler()
        }
}


func CapitalEventHandlerFactory_GetInstance(groupInterface *Group) *CapitalEventHandler {
CapitalEventHandlerFactory_EnsureInitialized()

        var groupId int = int(groupInterface.GetGroupId()); _ = groupId
        return (*CapitalEventHandlerFactory_CapitalEventHandlerArray_Access())[groupId]
}


func CapitalEventHandlerFactory_RemoveAll() {
CapitalEventHandlerFactory_EnsureInitialized()

        for index := int(len((*CapitalEventHandlerFactory_CapitalEventHandlerArray_Access())) - 1); index >= 0; index-- {
            (*CapitalEventHandlerFactory_CapitalEventHandlerArray_Access())[index].RemoveAllListeners()
        }
}

var CapitalEventHandlerFactory_classInit JavaClassInit
func CapitalEventHandlerFactory_EnsureInitialized() {
CapitalEventHandlerFactory_classInit.Ensure(func() {
CapitalEventHandlerFactory_CapitalEventHandlerArray = make([]*CapitalEventHandler, 10)
CapitalEventHandlerFactory_StaticBlock1()
})
}
func CapitalEventHandlerFactory_CapitalEventHandlerArray_Access() *[]*CapitalEventHandler { CapitalEventHandlerFactory_EnsureInitialized(); return &CapitalEventHandlerFactory_CapitalEventHandlerArray }
