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

type PathData struct {
    OFFSET int
}

var PathData_Instance *PathData 

func (this *PathData) initFields() {
    this.OFFSET = 400
}

func NewPathData() *PathData {
javaObject := new(PathData)
 return JavaInit_NewPathData(javaObject, javaObject) }
func JavaInit_NewPathData(this *PathData, javaSelf any) *PathData {
PathData_EnsureInitialized()

    
    this.initFields()
    return this
}


func PathData_GetInstance() *PathData {
PathData_EnsureInitialized()

        return (*PathData_Instance_Access())
}

var PathData_classInit JavaClassInit
func PathData_EnsureInitialized() {
PathData_classInit.Ensure(func() {
PathData_Instance = NewPathData()
})
}
func PathData_Instance_Access() **PathData { PathData_EnsureInitialized(); return &PathData_Instance }
