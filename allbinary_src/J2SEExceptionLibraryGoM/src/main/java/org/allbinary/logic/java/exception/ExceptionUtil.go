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

//ActualPlatform
type ExceptionUtil struct {
    NONE string
}

var ExceptionUtil_Instance *ExceptionUtil 
var ExceptionUtil_PRETEND_EXCEPTION error 

func (this *ExceptionUtil) initFields() {
    this.NONE = "No Stack Trace"
}


func ExceptionUtil_GetInstance() *ExceptionUtil {
ExceptionUtil_EnsureInitialized()

        return (*ExceptionUtil_Instance_Access())
}


func NewExceptionUtil() *ExceptionUtil {
javaObject := new(ExceptionUtil)
 return JavaInit_NewExceptionUtil(javaObject, javaObject) }
func JavaInit_NewExceptionUtil(this *ExceptionUtil, javaSelf any) *ExceptionUtil {
ExceptionUtil_EnsureInitialized()

    
    this.initFields()
    return this
}


func (this *ExceptionUtil) GetStackTrace(e error) string {
        if e != nil {
            var byteArrayOutputStream *ByteArrayOutputStream = NewByteArrayOutputStream(); _ = byteArrayOutputStream
            var printStream *PrintStream = NewPrintStream(byteArrayOutputStream); _ = printStream
            fmt.Fprintln(Java_PrintWriter(printStream), e)
            var output string = JavaDesktopString(byteArrayOutputStream); _ = output
            return output
        }
        return this.NONE
}

var ExceptionUtil_classInit JavaClassInit
func ExceptionUtil_EnsureInitialized() {
ExceptionUtil_classInit.Ensure(func() {
ExceptionUtil_Instance = NewExceptionUtil()
ExceptionUtil_PRETEND_EXCEPTION = errors.New(JavaDesktopString("Not Really An Exception"))
})
}
func ExceptionUtil_Instance_Access() **ExceptionUtil { ExceptionUtil_EnsureInitialized(); return &ExceptionUtil_Instance }
func ExceptionUtil_PRETEND_EXCEPTION_Access() *error { ExceptionUtil_EnsureInitialized(); return &ExceptionUtil_PRETEND_EXCEPTION }
