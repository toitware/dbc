// Copyright (C) 2021 Toitware ApS. All rights reserved.

package main

import (
	"bytes"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"strconv"
	"strings"

	// TODO: Once https://github.com/einride/can-go/pull/42 is in, use 'einride/can-go' again and remove 'toitware/can-go'
	"github.com/toitware/can-go/pkg/dbc"

	"github.com/spf13/cobra"
	"github.com/toitware/dbc/dbc-gen/toit"
)

func main() {
	cmd := &cobra.Command{
		Use:   "dbc-gen",
		Short: "generate toit stubs from DBC files",
		RunE:  genStubs,
	}
	cmd.Flags().StringP("output", "o", "-", "output file for the generate code. Default to '-', stdout.")

	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func genStubs(cmd *cobra.Command, args []string) error {
	output, err := cmd.Flags().GetString("output")
	if err != nil {
		return err
	}

	var msgs []*dbc.MessageDef
	multiplexerValues := map[dbc.MessageID][]*dbc.SignalMultiplexValueDef{}
	valueDescriptions := map[dbc.MessageID][]*dbc.ValueDescriptionsDef{}
	floatSignals := map[dbc.MessageID]map[dbc.Identifier]bool{}

	for _, file := range args {
		data, err := ioutil.ReadFile(file)
		if err != nil {
			return err
		}

		p := dbc.NewParser(file, data)

		if err := p.Parse(); err != nil {
			return err
		}

		for _, d := range p.File().Defs {
			switch def := d.(type) {
			case *dbc.MessageDef:
				msgs = append(msgs, def)
			case *dbc.SignalMultiplexValueDef:
				list := multiplexerValues[def.MessageID]
				list = append(list, def)
				multiplexerValues[def.MessageID] = list
			case *dbc.ValueDescriptionsDef:
				list := valueDescriptions[def.MessageID]
				list = append(list, def)
				valueDescriptions[def.MessageID] = list
			case *dbc.SignalValueTypeDef:
				if def.SignalValueType != dbc.SignalValueTypeInt {
					if floatSignals[def.MessageID] == nil {
						floatSignals[def.MessageID] = map[dbc.Identifier]bool{}
					}
					floatSignals[def.MessageID][def.SignalName] = true
				}
			}
		}
	}

	var buffer bytes.Buffer
	w := toit.NewWriter(&buffer)
	w.Import("dbc")

	for _, msg := range msgs {
		if err := processMessage(msg, multiplexerValues[msg.MessageID], valueDescriptions[msg.MessageID], floatSignals[msg.MessageID], w); err != nil {
			return err
		}
	}

	if output == "-" {
		_, err := io.Copy(os.Stdout, &buffer)
		return err
	} else {
		return ioutil.WriteFile(output, buffer.Bytes(), 0644)
	}
}

type Multiplex struct {
	MultiplexerSwitch dbc.Identifier
	// The signal is present if the value of the switch is in this range.
	RangeStart uint64
	RangeEnd   uint64
}
type Message struct {
	Message              *dbc.MessageDef
	ExtendedMultiplexers []*dbc.SignalMultiplexValueDef
	SignalsByName        map[dbc.Identifier]dbc.SignalDef
	MultiplexedBy        map[dbc.Identifier][]dbc.Identifier
	MultiplexSignals     map[dbc.Identifier]*Multiplex
	FloatSignals         map[dbc.Identifier]bool
}

// signalGroups returns the signals that are multiplexed by the given switch.
// Signals that are present for the same values of the switch are in the same group.
func (m *Message) signalGroups(multiplexerSwitch dbc.Identifier) [][]dbc.Identifier {
	var groups [][]dbc.Identifier
	indexes := map[Multiplex]int{}
	for _, s := range m.MultiplexedBy[multiplexerSwitch] {
		key := *m.MultiplexSignals[s]
		index, ok := indexes[key]
		if !ok {
			index = len(groups)
			indexes[key] = index
			groups = append(groups, nil)
		}
		groups[index] = append(groups[index], s)
	}
	return groups
}

// multiplexerSwitch returns the signal that is itself a multiplexer switch, if there is one.
func (m *Message) multiplexerSwitch(signals []dbc.Identifier) *dbc.SignalDef {
	for _, name := range signals {
		if s := m.SignalsByName[name]; s.IsMultiplexerSwitch {
			return &s
		}
	}
	return nil
}

func processMessage(msg *dbc.MessageDef, extMultiplexers []*dbc.SignalMultiplexValueDef, valueDescriptions []*dbc.ValueDescriptionsDef, floatSignals map[dbc.Identifier]bool, w *toit.Writer) error {
	message := &Message{
		Message:              msg,
		ExtendedMultiplexers: extMultiplexers,
		SignalsByName:        map[dbc.Identifier]dbc.SignalDef{},
		MultiplexedBy:        map[dbc.Identifier][]dbc.Identifier{},
		MultiplexSignals:     map[dbc.Identifier]*Multiplex{},
		FloatSignals:         floatSignals,
	}
	for _, s := range msg.Signals {
		message.SignalsByName[s.Name] = s
	}

	for _, m := range extMultiplexers {
		message.MultiplexSignals[m.Signal] = &Multiplex{
			MultiplexerSwitch: m.MultiplexerSwitch,
			RangeStart:        m.RangeStart,
			RangeEnd:          m.RangeEnd,
		}
		message.MultiplexedBy[m.MultiplexerSwitch] = append(message.MultiplexedBy[m.MultiplexerSwitch], m.Signal)
	}
	var multiplexerSwitch dbc.SignalDef
	for _, s := range msg.Signals {
		if s.IsMultiplexerSwitch && !s.IsMultiplexed {
			multiplexerSwitch = s
			break
		}
	}
	var baseSignals []dbc.Identifier
	for _, s := range msg.Signals {
		if s.IsMultiplexed {
			if _, ok := message.MultiplexSignals[s.Name]; !ok {
				message.MultiplexSignals[s.Name] = &Multiplex{
					MultiplexerSwitch: multiplexerSwitch.Name,
					RangeStart:        s.MultiplexerSwitch,
					RangeEnd:          s.MultiplexerSwitch,
				}
				message.MultiplexedBy[multiplexerSwitch.Name] = append(message.MultiplexedBy[multiplexerSwitch.Name], s.Name)
			}
		} else {
			baseSignals = append(baseSignals, s.Name)
		}
	}

	processMultiplexMessage(message, baseSignals, nil, "", valueDescriptions, w)

	w.StartClass(string(msg.Name)+"Decoder", "", "dbc.Decoder")

	w.StartFunctionDecl("id")
	w.EndFunctionDecl("int")
	w.ReturnStart()
	w.Argument(string(msg.Name) + ".ID")
	w.ReturnEnd()
	w.EndFunction()

	w.StartFunctionDecl("decode")
	w.Parameter("reader", "dbc.Reader")
	w.EndFunctionDecl(string(msg.Name))

	processDecodeMessage(message, baseSignals, nil, "", w)

	w.EndFunction()

	w.EndClass()

	return nil
}

func processMultiplexMessage(msg *Message, signals []dbc.Identifier, baseSignals []dbc.Identifier, baseName string, valueDescriptions []*dbc.ValueDescriptionsDef, w *toit.Writer) {
	newName := string(msg.Message.Name)
	if baseName != "" {
		newName = baseName + "_" + string(signals[0])
	}

	w.StartClass(newName, baseName)

	w.StaticConst("ID", "int", strconv.FormatUint(uint64(msg.Message.MessageID.ToCAN()), 10))
	w.NewLine()

	for _, valueDescription := range valueDescriptions {
		processValueDescription(w, valueDescription)
	}

	for _, s := range signals {
		w.Variable(signalName(s), "num", "0")
		w.EndAssignment()
	}

	w.NewLine()

	w.StartConstructorDecl("")
	w.EndConstructorDecl()
	w.EndConstructor()

	if len(baseSignals)+len(signals) > 0 {
		w.StartConstructorDecl("")

		for _, s := range baseSignals {
			w.Parameter(signalName(s), "")
		}

		for _, s := range signals {
			w.Parameter("."+signalName(s), "")
		}
		w.EndConstructorDecl()
		w.StartCall("super")
		for _, s := range baseSignals {
			w.Argument(signalName(s))
		}
		w.EndCall()
		w.EndConstructor()
	}

	w.EndClass()
	w.NewLine()

	if multiplexerSwitch := msg.multiplexerSwitch(signals); multiplexerSwitch != nil {
		for _, group := range msg.signalGroups(multiplexerSwitch.Name) {
			processMultiplexMessage(msg, group, append(baseSignals, signals...), newName, nil, w)
		}
	}
}

func processDecodeMessage(msg *Message, signals []dbc.Identifier, baseSignals []dbc.Identifier, baseName string, w *toit.Writer) {
	name := string(msg.Message.Name)
	if baseName != "" {
		name = baseName + "_" + string(signals[0])
	}

	args := ""
	for _, s := range baseSignals {
		args += " " + string(s)
	}
	for _, s := range signals {
		args += " " + string(s)
	}

	for _, s := range signals {
		processSignal(w, msg, msg.SignalsByName[s])
	}

	if multiplexerSwitch := msg.multiplexerSwitch(signals); multiplexerSwitch != nil {
		for _, group := range msg.signalGroups(multiplexerSwitch.Name) {
			m := msg.MultiplexSignals[group[0]]
			if m.RangeStart == m.RangeEnd {
				w.Literal(fmt.Sprintf("if %s == %d", multiplexerSwitch.Name, m.RangeStart))
			} else {
				w.Literal(fmt.Sprintf("if %d <= %s <= %d", m.RangeStart, multiplexerSwitch.Name, m.RangeEnd))
			}
			w.StartBlock(false)

			processDecodeMessage(msg, group, append(baseSignals, signals...), name, w)

			w.EndBlock(false)
		}
	}
	w.Variable("message", name, name+args)
	w.ReturnStart()
	w.Argument("message")
	w.ReturnEnd()
}

func processSignal(w *toit.Writer, msg *Message, s dbc.SignalDef) {
	w.Variable(signalName(s.Name), "num", "0")
	w.StartAssignment(signalName(s.Name))
	w.StartCall(" reader.read")
	w.Argument(strconv.Itoa(int(s.StartBit)))
	w.Argument(strconv.Itoa(int(s.Size)))
	if msg.FloatSignals[s.Name] {
		w.Argument("--float")
	} else if s.IsSigned {
		w.Argument("--signed")
	}
	if s.IsBigEndian {
		w.Argument("--big_endian")
	}
	w.EndAssignment()
	w.EndCall()
	// Check if it requires to be converted.
	if s.Maximum != float64(int(1)<<(s.Size-1)) || s.Minimum != 0 || s.Factor != 1 || s.Pos.Offset != 0 {
		w.StartAssignment(signalName(s.Name))
		w.StartCall(" dbc.to_physical")
		w.Argument(signalName(s.Name))
		w.Argument(strconv.FormatFloat(s.Factor, 'g', -1, 64))
		w.Argument(strconv.FormatFloat(s.Offset, 'g', -1, 64))
		w.Argument(strconv.FormatFloat(s.Minimum, 'g', -1, 64))
		w.Argument(strconv.FormatFloat(s.Maximum, 'g', -1, 64))
		w.EndCall()
		w.EndAssignment()
		w.NewLine()
	}
}

func processValueDescription(w *toit.Writer, valueDescription *dbc.ValueDescriptionsDef) {
	w.EndLine()
	prefix := toit.ToSnakeCase(signalName(valueDescription.SignalName))
	names := valueNames(prefix, valueDescription.ValueDescriptions)
	for i, value := range valueDescription.ValueDescriptions {
		w.StaticConst(names[i], "num", strconv.FormatFloat(value.Value, 'g', -1, 64))
	}
	w.NewLine()
}

// valueNames returns a unique constant name for each of the values.
func valueNames(prefix string, values []dbc.ValueDescriptionDef) []string {
	var names []string
	used := map[string]bool{}
	for _, value := range values {
		name := strings.ToUpper(prefix + "_" + toit.ToIdentifierPart(toit.ToSnakeCase(value.Description)))
		if used[name] {
			// Different descriptions can lead to the same name. Add the value.
			name += "_" + toit.ToIdentifierPart(strconv.FormatFloat(value.Value, 'g', -1, 64))
		}
		// Still not unique if, for example, the values are 3 and -3.
		unique := name
		for i := 2; used[unique]; i++ {
			unique = name + "_" + strconv.Itoa(i)
		}
		used[unique] = true
		names = append(names, unique)
	}
	return names
}

func signalName(name dbc.Identifier) string {
	return string(name)
}
