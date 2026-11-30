/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2022 AllBinary 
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

type XmlDocumentHelper struct {
    LogUtil *LogUtil
    INDENT_NUMBER string
    Indent int
    IgnoreDeclaration bool
}

var XmlDocumentHelper_Instance *XmlDocumentHelper = NewXmlDocumentHelper()

func (this *XmlDocumentHelper) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.INDENT_NUMBER = "indent-number"
    
    
}


func XmlDocumentHelper_GetInstance() *XmlDocumentHelper {
        return XmlDocumentHelper_Instance
}


func NewXmlDocumentHelper() *XmlDocumentHelper {
    this := &XmlDocumentHelper{}
    this.initFields()
        this.Init(4, true)
    return this
}


// synchronized
func (this *XmlDocumentHelper) Init(indent int, ignoreDeclaration bool) {
        this.Indent = indent
        this.IgnoreDeclaration = ignoreDeclaration
}


// throws TransformerConfigurationException
func (this *XmlDocumentHelper) CreateTransformer_1(indent int, ignoreDeclaration bool) *Transformer {
        var booleanFactory *BooleanFactory = BooleanFactory_GetInstance(); _ = booleanFactory
        var transformerFactory *TransformerFactory = TransformerFactory_NewInstance(); _ = transformerFactory
        transformerFactory.SetAttribute(this.INDENT_NUMBER, indent)
        var transformer *Transformer = transformerFactory.NewTransformer(); _ = transformer
        transformer.SetOutputProperty(OutputKeys_ENCODING, CharacterSetData_GetInstance().UTF_8)
        transformer.SetOutputProperty(OutputKeys_OMIT_XML_DECLARATION, func() string { if ignoreDeclaration { return booleanFactory.YES }; return booleanFactory.NO }())
        transformer.SetOutputProperty(OutputKeys_INDENT, booleanFactory.YES)
        return transformer
}

// Java overloads of XmlDocumentHelper.createTransformer
func (this *XmlDocumentHelper) CreateTransformer(args ...any) *Transformer {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 2 && Java_IsArg[int](args[0], pass) && Java_IsArg[bool](args[1], pass) {
            return this.CreateTransformer_1(Java_Arg[int](args[0]), Java_Arg[bool](args[1]))
        }
        if len(args) == 0 {
            return this.CreateTransformer_2()
        }
    }
    panic("No Java overload of XmlDocumentHelper.createTransformer for the arguments")
}


// throws TransformerConfigurationException
func (this *XmlDocumentHelper) CreateTransformer_2() *Transformer {
        var currentIndent int; _ = currentIndent
        var currentIgnoreDeclaration bool; _ = currentIgnoreDeclaration
        { // synchronized (this)
            currentIndent = this.Indent
            currentIgnoreDeclaration = this.IgnoreDeclaration
        }
        return this.CreateTransformer(currentIndent, currentIgnoreDeclaration)
}


// throws Exception
func (this *XmlDocumentHelper) Format(xmlString string) string {
        return this.FormatWithTransformer(xmlString, this.CreateTransformer())
}


// throws Exception
func (this *XmlDocumentHelper) FormatWithTransformer(xmlString string, transformer *Transformer) string {
        var src *InputSource = NewInputSource(NewStringReader(xmlString)); _ = src
        var document Document = DocumentBuilderFactory_NewInstance().NewDocumentBuilder().Parse(src); _ = document
        var out IWriter = NewStringWriter(); _ = out
        transformer.Transform(NewDOMSource(document), NewStreamResult(out))
        return fmt.Sprint(out)
}


// throws Exception
func XmlDocumentHelper_ToString(document Document) string {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 string) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            panic(e)
                }
            }()
            var domSource *DOMSource = NewDOMSource(document); _ = domSource
            var byteArrayOutputStream *ByteArrayOutputStream = NewByteArrayOutputStream(); _ = byteArrayOutputStream
            var streamResult *StreamResult = NewStreamResult(byteArrayOutputStream); _ = streamResult
            var copyTransformerFactory *TransformerFactory = TransformerFactory_NewInstance(); _ = copyTransformerFactory
            var copyTransformer *Transformer = copyTransformerFactory.NewTransformer(); _ = copyTransformer
            copyTransformer.Transform(domSource, streamResult)
            tryControl1, tryResult1 = 1, fmt.Sprint(byteArrayOutputStream); return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
    panic("unreachable")
}

