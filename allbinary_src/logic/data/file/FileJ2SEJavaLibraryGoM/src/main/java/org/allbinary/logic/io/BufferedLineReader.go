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

type BufferedLineReader struct {
    TmpIn *BufferedReader
}


func (this *BufferedLineReader) initFields() {
    
}


func NewBufferedLineReader(file *AbFile) *BufferedLineReader {
javaObject := new(BufferedLineReader)
 return JavaInit_NewBufferedLineReader(javaObject, javaObject, file) }
func JavaInit_NewBufferedLineReader(this *BufferedLineReader, javaSelf any, file *AbFile) *BufferedLineReader {
    
    this.initFields()
        this.TmpIn = NewBufferedReader(NewFileReader(AbFileNativeUtil_Get(file)))
    return this
}


func (this *BufferedLineReader) ReadUpToLines(readAheadIndex int64) {
}


// throws Exception
func (this *BufferedLineReader) ReadLine() string {
        return this.TmpIn.ReadLine()
}


// throws Exception
func (this *BufferedLineReader) Ready() bool {
        return this.TmpIn.Ready()
}


func (this *BufferedLineReader) GetSize() int64 {
        return 0
}


func (this *BufferedLineReader) GetCurrent() int {
        return 0
}

