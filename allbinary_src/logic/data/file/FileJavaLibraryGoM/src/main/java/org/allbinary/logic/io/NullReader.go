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

type NullReader struct {
    Reader
}

var NullReader_NULL_READER *NullReader 

func NewNullReader() *NullReader {
javaObject := new(NullReader)
 return JavaInit_NewNullReader(javaObject, javaObject) }
func JavaInit_NewNullReader(this *NullReader, javaSelf any) *NullReader {
NullReader_EnsureInitialized()

    
    this.Reader = *NewReader()
    return this
}


// throws IOException
func (this *NullReader) Read_1() int {
        return -1
}

// Java overloads of NullReader.read
func (this *NullReader) Read(args ...any) int {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 0 {
            return this.Read_1()
        }
        if len(args) == 3 && Java_IsArg[[]rune](args[0], pass) && Java_IsArg[int](args[1], pass) && Java_IsArg[int](args[2], pass) {
            return this.Read_2(Java_Arg[[]rune](args[0]), Java_Arg[int](args[1]), Java_Arg[int](args[2]))
        }
    }
    return this.Reader.Read(args...)
}


// throws IOException
func (this *NullReader) Read_2(cbuf []rune, off int, len_ int) int {
        return -1
}


// throws IOException
func (this *NullReader) Ready() bool {
        return false
}


// throws IOException
func (this *NullReader) Skip(n int64) int64 {
        return 0
}


func (this *NullReader) Close() {
}


var NullReader_classInit JavaClassInit
func NullReader_EnsureInitialized() {
NullReader_classInit.Ensure(func() {
NullReader_NULL_READER = NewNullReader()
})
}
func NullReader_NULL_READER_Access() **NullReader { NullReader_EnsureInitialized(); return &NullReader_NULL_READER }
