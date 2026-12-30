/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2026 AllBinary 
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

//Handle the differences in the public platform vs the raw JS build
type MEUtil struct {
}

var MEUtil_Instance *MEUtil 

func NewMEUtil() *MEUtil {
javaObject := new(MEUtil)
 return JavaInit_NewMEUtil(javaObject, javaObject) }
func JavaInit_NewMEUtil(this *MEUtil, javaSelf any) *MEUtil {
MEUtil_EnsureInitialized()

    
    return this
}


func MEUtil_GetInstance() *MEUtil {
MEUtil_EnsureInitialized()

        return (*MEUtil_Instance_Access())
}


func (this *MEUtil) AppendItem(form ICommandForm, item ILcduiItem) {
form = JavaDesktopDynamic(form)

item = JavaDesktopDynamic(item)

        MIDPUtil_GetInstance().AppendItem(form, item)
}


var MEUtil_classInit JavaClassInit
func MEUtil_EnsureInitialized() {
MEUtil_classInit.Ensure(func() {
MEUtil_Instance = NewMEUtil()
})
}
func MEUtil_Instance_Access() **MEUtil { MEUtil_EnsureInitialized(); return &MEUtil_Instance }
