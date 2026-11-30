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

type WindowsHardware struct {
    ComponentInterfaceVector IBasicArrayList
    VideoInterfaceVector IBasicArrayList
    HardDriveControllerInterfaceVector IBasicArrayList
    CpuInterfaceVector IBasicArrayList
    UsbInterfaceVector IBasicArrayList
    EthernetInterfaceVector IBasicArrayList
    MultimediaInterfaceVector IBasicArrayList
    FireWireInterfaceVector IBasicArrayList
    BridgeInterfaceVector IBasicArrayList
    HardDriveInterfaceVector IBasicArrayList
    MacInterfaceVector IBasicArrayList
    MonitorInterfaceVector IBasicArrayList
    NAME string
    MINHARDWARE int
    ComponentFactory *ComponentFactory
}

// Implements HardwareInterface


func (this *WindowsHardware) initFields() {
    
    
    
    
    
    
    
    
    
    
    
    
    this.NAME = "Windows Hardware Profile"
    this.MINHARDWARE = 0
    this.ComponentFactory = ComponentFactory_GetInstance()
}


func NewWindowsHardware() *WindowsHardware {
    this := &WindowsHardware{}
    this.initFields()
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            panic(e)
                }
            }()
            this.ComponentInterfaceVector = NewBasicArrayListD()
            this.VideoInterfaceVector = NewBasicArrayListD()
            this.HardDriveControllerInterfaceVector = NewBasicArrayListD()
            this.CpuInterfaceVector = NewBasicArrayListD()
            this.UsbInterfaceVector = NewBasicArrayListD()
            this.EthernetInterfaceVector = NewBasicArrayListD()
            this.MultimediaInterfaceVector = NewBasicArrayListD()
            this.FireWireInterfaceVector = NewBasicArrayListD()
            this.BridgeInterfaceVector = NewBasicArrayListD()
            this.HardDriveInterfaceVector = NewBasicArrayListD()
            this.MacInterfaceVector = NewBasicArrayListD()
            this.MonitorInterfaceVector = NewBasicArrayListD()
            if this.ComponentInterfaceVector.Size() < this.MINHARDWARE {
                panic(errors.New(fmt.Sprint("Not Enough Data For A Valid License On Windows")))
            }
            return
        }(); tryControl1 == 1 {
            return this
        }
    return this
}


func (this *WindowsHardware) GetComponentType(component string) string {
        if strings.Index(component, string(fmt.Sprint(this.ComponentFactory.ETHERNET))) >= 0 {
            return fmt.Sprint(this.ComponentFactory.ETHERNET)
        } else if strings.Index(component, string(fmt.Sprint(this.ComponentFactory.BRIDGE))) >= 0 {
            return fmt.Sprint(this.ComponentFactory.BRIDGE)
        } else if strings.Index(component, string(fmt.Sprint(this.ComponentFactory.IDE))) >= 0 {
            return fmt.Sprint(this.ComponentFactory.IDE)
        } else if strings.Index(component, string(fmt.Sprint(this.ComponentFactory.MULTIMEDIA))) >= 0 {
            return fmt.Sprint(this.ComponentFactory.MULTIMEDIA)
        } else if strings.Index(component, string(fmt.Sprint(this.ComponentFactory.SCSI))) >= 0 {
            return fmt.Sprint(this.ComponentFactory.SCSI)
        } else if strings.Index(component, string(fmt.Sprint(this.ComponentFactory.USB))) >= 0 {
            return fmt.Sprint(this.ComponentFactory.USB)
        } else if strings.Index(component, string(fmt.Sprint(this.ComponentFactory.VGA))) >= 0 {
            return fmt.Sprint(this.ComponentFactory.VGA)
        } else {
            return ""
        }
    panic("unreachable")
}


func (this *WindowsHardware) GetMultimedia(index int) MediaInterface {
        return func() MediaInterface { value := any(this.MultimediaInterfaceVector.Get(index)); if value == nil { var zero MediaInterface; return zero }; return value.(MediaInterface) }()
}


func (this *WindowsHardware) GetBridge(index int) BridgeInterface {
        return func() BridgeInterface { value := any(this.BridgeInterfaceVector.Get(index)); if value == nil { var zero BridgeInterface; return zero }; return value.(BridgeInterface) }()
}


func (this *WindowsHardware) GetCpu(index int) CpuInterface {
        return func() CpuInterface { value := any(this.CpuInterfaceVector.Get(index)); if value == nil { var zero CpuInterface; return zero }; return value.(CpuInterface) }()
}


func (this *WindowsHardware) GetEthernet(index int) EthernetInterface {
        return func() EthernetInterface { value := any(this.EthernetInterfaceVector.Get(index)); if value == nil { var zero EthernetInterface; return zero }; return value.(EthernetInterface) }()
}


func (this *WindowsHardware) GetFireWire(index int) FireWireInterface {
        return func() FireWireInterface { value := any(this.FireWireInterfaceVector.Get(index)); if value == nil { var zero FireWireInterface; return zero }; return value.(FireWireInterface) }()
}


func (this *WindowsHardware) GetHardDriveController(index int) HardDriveControllerInterface {
        return func() HardDriveControllerInterface { value := any(this.HardDriveControllerInterfaceVector.Get(index)); if value == nil { var zero HardDriveControllerInterface; return zero }; return value.(HardDriveControllerInterface) }()
}


func (this *WindowsHardware) GetHardDrive(index int) HardDriveInterface {
        return func() HardDriveInterface { value := any(this.HardDriveInterfaceVector.Get(index)); if value == nil { var zero HardDriveInterface; return zero }; return value.(HardDriveInterface) }()
}


func (this *WindowsHardware) GetMachineAccessControlAddress(index int) MachineAccessControlAddressInterface {
        return func() MachineAccessControlAddressInterface { value := any(this.MacInterfaceVector.Get(index)); if value == nil { var zero MachineAccessControlAddressInterface; return zero }; return value.(MachineAccessControlAddressInterface) }()
}


func (this *WindowsHardware) GetMonitor(index int) MonitorInterface {
        return func() MonitorInterface { value := any(this.MonitorInterfaceVector.Get(index)); if value == nil { var zero MonitorInterface; return zero }; return value.(MonitorInterface) }()
}


func (this *WindowsHardware) GetUsb(index int) UsbInterface {
        return func() UsbInterface { value := any(this.UsbInterfaceVector.Get(index)); if value == nil { var zero UsbInterface; return zero }; return value.(UsbInterface) }()
}


func (this *WindowsHardware) GetVideo(index int) VideoInterface {
        return func() VideoInterface { value := any(this.VideoInterfaceVector.Get(index)); if value == nil { var zero VideoInterface; return zero }; return value.(VideoInterface) }()
}


func (this *WindowsHardware) GetComponent(index int) HardwareComponentInterface {
        return func() HardwareComponentInterface { value := any(this.ComponentInterfaceVector.Get(index)); if value == nil { var zero HardwareComponentInterface; return zero }; return value.(HardwareComponentInterface) }()
}


func (this *WindowsHardware) ToString() string {
        var hardwareBuffer *StringMaker = NewStringMaker(); _ = hardwareBuffer
        var size int = this.ComponentInterfaceVector.Size(); _ = size
        for index := int(0); index < size; index++ {
            var componentInterface HardwareComponentInterface = func() HardwareComponentInterface { value := any(this.ComponentInterfaceVector.Get(index)); if value == nil { var zero HardwareComponentInterface; return zero }; return value.(HardwareComponentInterface) }(); _ = componentInterface
            hardwareBuffer.Append(fmt.Sprint(componentInterface))
            hardwareBuffer.Append(CommonSeps_GetInstance().NEW_LINE)
        }
        return fmt.Sprint(hardwareBuffer)
}

func (this *WindowsHardware) String() string {
    return this.ToString()
}


func (this *WindowsHardware) CompareTo(hardwareInterface HardwareInterface) bool {
        return true
}


func (this *WindowsHardware) Difference(hardwareInterface HardwareInterface) *ABHashtable[any, any] {
        return StdUtil_GetInstance().NULL_TABLE
}

