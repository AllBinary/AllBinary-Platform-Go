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

type MathData struct {
    EQUALS string
    PLUS string
    GREATER_THAN string
    MINUS string
    DIVIDE string
    MULTIPLY string
}

var MathData_Instance *MathData 

func (this *MathData) initFields() {
    
    this.PLUS = "+"
    this.GREATER_THAN = ">"
    
    
    
}


func MathData_GetInstance() *MathData {
MathData_EnsureInitialized()

        return (*MathData_Instance_Access())
}


func NewMathData() *MathData {
javaObject := new(MathData)
 return JavaInit_NewMathData(javaObject, javaObject) }
func JavaInit_NewMathData(this *MathData, javaSelf any) *MathData {
MathData_EnsureInitialized()

    
    this.initFields()
        var commonSeps *CommonSeps = CommonSeps_GetInstance(); _ = commonSeps
        this.EQUALS = commonSeps.EQUALS
        this.MINUS = commonSeps.DASH
        this.DIVIDE = commonSeps.FORWARD_SLASH
        this.MULTIPLY = CommonPhoneStrings_GetInstance().STAR
    return this
}


var MathData_classInit JavaClassInit
func MathData_EnsureInitialized() {
MathData_classInit.Ensure(func() {
MathData_Instance = NewMathData()
})
}
func MathData_Instance_Access() **MathData { MathData_EnsureInitialized(); return &MathData_Instance }
