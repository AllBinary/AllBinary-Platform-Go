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

type TransformInfoDomNode struct {
    LogUtil *LogUtil
    TransformInfoInterface TransformInfoInterface
    MappedName string
}

// The Java class TransformInfoDomNode has subclasses so its variables are this interface
type ITransformInfoDomNode interface {
    TransformInfoDomNode_() *TransformInfoDomNode
    GetTransformInfoInterface() TransformInfoInterface
    GetMappedName() string
    GetReplaceKey() string
}

func (this *TransformInfoDomNode) TransformInfoDomNode_() *TransformInfoDomNode {
    return this
}


func (this *TransformInfoDomNode) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    
    
}




// Java overloads of new TransformInfoDomNode
func NewTransformInfoDomNode(args ...any) *TransformInfoDomNode {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 1 && Java_IsArg[*Node](args[0], pass) {
            return NewTransformInfoDomNode_1(Java_Arg[*Node](args[0]))
        }
        if len(args) == 1 && Java_IsArg[TransformInfoInterface](args[0], pass) {
            return NewTransformInfoDomNode_2(Java_Arg[TransformInfoInterface](args[0]))
        }
        if len(args) == 2 && Java_IsArg[TransformInfoInterface](args[0], pass) && Java_IsArg[string](args[1], pass) {
            return NewTransformInfoDomNode_3(Java_Arg[TransformInfoInterface](args[0]), Java_Arg[string](args[1]))
        }
        if len(args) == 2 && Java_IsArg[string](args[0], pass) && Java_IsArg[string](args[1], pass) {
            return NewTransformInfoDomNode_4(Java_Arg[string](args[0]), Java_Arg[string](args[1]))
        }
    }
    panic("No Java overload of new TransformInfoDomNode for the arguments")
}
func NewTransformInfoDomNode_1(node *Node) *TransformInfoDomNode {
    this := &TransformInfoDomNode{}
    this.initFields()
        if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().VIEW) {
            this.LogUtil.PutF("Constructing TransformInfo From TransformInfoDomNode: " + fmt.Sprint(node.GetNodeName()), this, "TransformInfoDomNode(Node node)")
        }
        var transformInfoData *TransformInfoData = TransformInfoData_GetInstance(); _ = transformInfoData
        var attributes *NamedNodeMap = node.GetAttributes(); _ = attributes
        var attrNode *Attr = func() *Attr { value := any(attributes.GetNamedItem(transformInfoData.NAME)); if value == nil { var zero *Attr; return zero }; return value.(*Attr) }(); _ = attrNode
        var name string = attrNode.GetValue(); _ = name
        var nodeList *NodeList = node.GetChildNodes(); _ = nodeList
        if nodeList.GetLength() > 1 {
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().VIEW) {
                var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
                stringBuffer.Append("Constructing Complete TransformInfo Node For: ")
                stringBuffer.Append(name)
                stringBuffer.Append(" with ")
                stringBuffer.Appendint(int(nodeList.GetLength()))
                stringBuffer.Append(" children")
                this.LogUtil.PutF(fmt.Sprint(stringBuffer), this, "TransformInfoObjectConfigComponent(Node node)")
            }
            var objectFileNameNode *Node = DomSearchHelper_GetNode(transformInfoData.OBJECTFILENAME, nodeList); _ = objectFileNameNode
            var objectFileName string = DomNodeHelper_GetTextNodeValue(objectFileNameNode); _ = objectFileName
            var objectConfigFileNameNode *Node = DomSearchHelper_GetNode(transformInfoData.OBJECTCONFIGFILENAME, nodeList); _ = objectConfigFileNameNode
            var objectConfigFileName string = DomNodeHelper_GetTextNodeValue(objectConfigFileNameNode); _ = objectConfigFileName
            var templateFileNameNode *Node = DomSearchHelper_GetNode(transformInfoData.TEMPLATEFILENAME, nodeList); _ = templateFileNameNode
            var templateFileName string = DomNodeHelper_GetTextNodeValue(templateFileNameNode); _ = templateFileName
            var dataFileNameNode *Node = DomSearchHelper_GetNode(transformInfoData.DATAFILENAME, nodeList); _ = dataFileNameNode
            var dataFileName string = DomNodeHelper_GetTextNodeValue(dataFileNameNode); _ = dataFileName
            this.TransformInfoInterface = func() TransformInfoInterface { value := any(NewTransformInfo(name, objectFileName, objectConfigFileName, templateFileName, dataFileName)); if value == nil { var zero TransformInfoInterface; return zero }; return value.(TransformInfoInterface) }()
        } else {
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().VIEW) {
                var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
                stringBuffer.Append("Constructing Partial TransformInfo Node For: ")
                stringBuffer.Append(name)
                stringBuffer.Append(" with ")
                stringBuffer.Appendint(int(nodeList.GetLength()))
                stringBuffer.Append(" children")
                this.LogUtil.PutF(fmt.Sprint(stringBuffer), this, "TransformInfoObjectConfigComponent(Node node)")
            }
            this.TransformInfoInterface = func() TransformInfoInterface { value := any(NewTransformInfo(name)); if value == nil { var zero TransformInfoInterface; return zero }; return value.(TransformInfoInterface) }()
        }
        var templateAttrNode *Attr = func() *Attr { value := any(attributes.GetNamedItem(transformInfoData.MAPPED)); if value == nil { var zero *Attr; return zero }; return value.(*Attr) }(); _ = templateAttrNode
        if templateAttrNode != nil {
            this.MappedName = templateAttrNode.GetValue()
        } else {
            this.MappedName = this.GetTransformInfoInterface().GetName()
        }
    return this
}


func NewTransformInfoDomNode_2(transformInfoInterface TransformInfoInterface) *TransformInfoDomNode {
    this := &TransformInfoDomNode{}
    this.initFields()
        this.TransformInfoInterface = transformInfoInterface
        this.MappedName = transformInfoInterface.GetName()
    return this
}


func NewTransformInfoDomNode_3(transformInfoInterface TransformInfoInterface, mappedName string) *TransformInfoDomNode {
    this := &TransformInfoDomNode{}
    this.initFields()
        this.TransformInfoInterface = transformInfoInterface
        this.MappedName = mappedName
    return this
}


func NewTransformInfoDomNode_4(name string, mappedName string) *TransformInfoDomNode {
    this := &TransformInfoDomNode{}
    this.initFields()
        this.TransformInfoInterface = NewTransformInfo(name)
        this.MappedName = mappedName
    return this
}


func (this *TransformInfoDomNode) GetTransformInfoInterface() TransformInfoInterface {
        return this.TransformInfoInterface
}


func (this *TransformInfoDomNode) GetMappedName() string {
        return this.MappedName
}


func (this *TransformInfoDomNode) GetReplaceKey() string {
        var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
        stringBuffer.Append("<transform:component name=\"")
        stringBuffer.Append("body")
        stringBuffer.Append("\"/>")
        var key string = fmt.Sprint(stringBuffer); _ = key
        if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().VIEW) {
            this.LogUtil.PutF("Component Key: " + key, this, "getReplaceKey()")
        }
        return key
}

