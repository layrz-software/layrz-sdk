package enums

// ModbusStatus defines the lifecycle status of a Modbus command.
type ModbusStatus string

const (
	// ModbusStatusPending indicates the request is waiting to be processed.
	ModbusStatusPending ModbusStatus = "PENDING"
	// ModbusStatusWaitingForSend indicates the request is ready to be sent but has not been dispatched yet.
	ModbusStatusWaitingForSend ModbusStatus = "WAITING_FOR_SEND"
	// ModbusStatusSent indicates the request has been sent to the device.
	ModbusStatusSent ModbusStatus = "SENT"
	// ModbusStatusAckReceived indicates an acknowledgment has been received from the device.
	ModbusStatusAckReceived ModbusStatus = "ACK_RECEIVED"
	// ModbusStatusCancelled indicates the request has been cancelled.
	ModbusStatusCancelled ModbusStatus = "CANCELLED"
)

// IsValid reports whether the status is one of the known Modbus statuses.
func (s ModbusStatus) IsValid() bool {
	switch s {
	case ModbusStatusPending,
		ModbusStatusWaitingForSend,
		ModbusStatusSent,
		ModbusStatusAckReceived,
		ModbusStatusCancelled:
		return true
	}
	return false
}
