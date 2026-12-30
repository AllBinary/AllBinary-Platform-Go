/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2025 AllBinary 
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

type SimpleFileUtil struct {
    LogUtil *LogUtil
    NULL_WRITER IWriter
    NULL_READER IReader
    CommonStrings *CommonStrings
    NullUtil *NullUtil
    StreamUtil *StreamUtil
}

var SimpleFileUtil_Instance *SimpleFileUtil 

func (this *SimpleFileUtil) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.NULL_WRITER = SimpleFileUtil_NullWriter()
    this.NULL_READER = SimpleFileUtil_NullReader()
    this.CommonStrings = CommonStrings_GetInstance()
    this.NullUtil = NullUtil_GetInstance()
    this.StreamUtil = StreamUtil_GetInstance()
}

func NewSimpleFileUtil() *SimpleFileUtil {
javaObject := new(SimpleFileUtil)
 return JavaInit_NewSimpleFileUtil(javaObject, javaObject) }
func JavaInit_NewSimpleFileUtil(this *SimpleFileUtil, javaSelf any) *SimpleFileUtil {
SimpleFileUtil_EnsureInitialized()

    
    this.initFields()
    return this
}


func SimpleFileUtil_GetInstance() *SimpleFileUtil {
SimpleFileUtil_EnsureInitialized()

        return (*SimpleFileUtil_Instance_Access())
}


func SimpleFileUtil_NullOutputStream() IOutputStream {
SimpleFileUtil_EnsureInitialized()

        return (*NullOutputStream_NULL_OUTPUT_STREAM_Access())
}


func SimpleFileUtil_NullWriter() IWriter {
SimpleFileUtil_EnsureInitialized()

        return (*NullWriter_NULL_WRITER_Access())
}


func SimpleFileUtil_NullReader() IReader {
SimpleFileUtil_EnsureInitialized()

        return (*NullReader_NULL_READER_Access())
}


func (this *SimpleFileUtil) LoadFileAsList(inputStream IInputStream, max_ int, byteArray1 []int8) IBasicArrayList {
        return this.LoadFileAsListReturnLine(inputStream, max_, byteArray1, 0)
}


func (this *SimpleFileUtil) LoadFileAsListReturnLine(inputStream IInputStream, max_ int, byteArray1 []int8, includeReturnLine int) IBasicArrayList {
        var stringList IBasicArrayList = NewBasicArrayListD(); _ = stringList
        if inputStream == nil {
            return stringList
        }
        var byteArray []int8 = this.NullUtil.NULL_BYTE_ARRAY; _ = byteArray
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 IBasicArrayList) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.StreamUtil.Close(inputStream)
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.ADD, e)
                }
            }()
            var outputStream2 *ByteArrayOutputStream = NewByteArrayOutputStream(max_); _ = outputStream2
            byteArray = this.StreamUtil.GetByteArray(inputStream, outputStream2, byteArray1)
            this.StreamUtil.Close(inputStream)
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        if byteArray == nil {
            return stringList
        }
        var size int = len(byteArray); _ = size
        var index int = 0; _ = index
        var startIndex int; _ = startIndex
        var returnLine int = 0; _ = returnLine
        for index < size {
            startIndex = index
            for index < size - 1 && int(byteArray[index]) != int(int8(Java_Int('\n'))) {
                index++
            }
            if includeReturnLine == 0 {
                if index > 0 && int(byteArray[index - 1]) == int(int8(Java_Int('\r'))) {
                    returnLine = 1
                } else {
                    returnLine = 0
                }
            }
            var s string = Java_StringFromBytes(byteArray[startIndex:startIndex + (index + includeReturnLine - returnLine - startIndex)]); _ = s
            stringList.Add(s)
            index++
        }
        return stringList
}


func (this *SimpleFileUtil) CreateStringFromArrayOfStrings(stringArray []string) string {
        var stringMaker *StringMaker = NewStringMaker(); _ = stringMaker
        var size int = len(stringArray); _ = size
        for index := int(0); index < size; index++ {
            stringMaker.Append(stringArray[index])
        }
        return JavaDesktopString(stringMaker)
}


var SimpleFileUtil_classInit JavaClassInit
func SimpleFileUtil_EnsureInitialized() {
SimpleFileUtil_classInit.Ensure(func() {
SimpleFileUtil_Instance = NewSimpleFileUtil()
})
}
func SimpleFileUtil_Instance_Access() **SimpleFileUtil { SimpleFileUtil_EnsureInitialized(); return &SimpleFileUtil_Instance }
