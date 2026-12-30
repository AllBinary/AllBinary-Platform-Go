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

type HttpData struct {
    EQUALS string
    PARAM_SEP string
    URL_PARAM_SEP string
    URL_LABEL string
}

var HttpData_Instance *HttpData 

func (this *HttpData) initFields() {
    
    
    
    this.URL_LABEL = "Url: "
}


func HttpData_GetInstance() *HttpData {
HttpData_EnsureInitialized()

        return (*HttpData_Instance_Access())
}


func NewHttpData() *HttpData {
javaObject := new(HttpData)
 return JavaInit_NewHttpData(javaObject, javaObject) }
func JavaInit_NewHttpData(this *HttpData, javaSelf any) *HttpData {
HttpData_EnsureInitialized()

    
    this.initFields()
        var commonSeps *CommonSeps = CommonSeps_GetInstance(); _ = commonSeps
        this.EQUALS = commonSeps.EQUALS
        this.PARAM_SEP = commonSeps.AMPERSAND
        this.URL_PARAM_SEP = commonSeps.QUESTION
    return this
}


var HttpData_classInit JavaClassInit
func HttpData_EnsureInitialized() {
HttpData_classInit.Ensure(func() {
HttpData_Instance = NewHttpData()
})
}
func HttpData_Instance_Access() **HttpData { HttpData_EnsureInitialized(); return &HttpData_Instance }
