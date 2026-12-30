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

type MidletStrings struct {
    COMMAND_ACTION string
}

var MidletStrings_Instance *MidletStrings 

func (this *MidletStrings) initFields() {
    this.COMMAND_ACTION = "commandAction"
}

func NewMidletStrings() *MidletStrings {
javaObject := new(MidletStrings)
 return JavaInit_NewMidletStrings(javaObject, javaObject) }
func JavaInit_NewMidletStrings(this *MidletStrings, javaSelf any) *MidletStrings {
MidletStrings_EnsureInitialized()

    
    this.initFields()
    return this
}


func MidletStrings_GetInstance() *MidletStrings {
MidletStrings_EnsureInitialized()

        return (*MidletStrings_Instance_Access())
}


var MidletStrings_classInit JavaClassInit
func MidletStrings_EnsureInitialized() {
MidletStrings_classInit.Ensure(func() {
MidletStrings_Instance = NewMidletStrings()
})
}
func MidletStrings_Instance_Access() **MidletStrings { MidletStrings_EnsureInitialized(); return &MidletStrings_Instance }
