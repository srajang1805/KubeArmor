// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Authors of KubeArmor

package feeder

import (
	"testing"

	tp "github.com/kubearmor/KubeArmor/KubeArmor/types"
	"k8s.io/utils/ptr"
)

func TestGetProtocolFromName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"tcp", "tcp", "protocol=TCP type=SOCK_STREAM"},
		{"udp", "udp", "protocol=UDP type=SOCK_DGRAM"},
		{"icmp", "icmp", "protocol=ICMP type=SOCK_RAW"},
		{"ipv6-icmp", "ipv6-icmp", "protocol=IPv6-ICMP type=SOCK_RAW"},
		{"sctp", "sctp", "protocol=SCTP type=SOCK_STREAM|SOCK_SEQPACKET"},
		{"case insensitive TCP", "TCP", "protocol=TCP type=SOCK_STREAM"},
		{"case insensitive UDP", "UDP", "protocol=UDP type=SOCK_DGRAM"},
		{"unknown protocol", "raw", "raw"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetProtocolFromName(tt.input)
			if got != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestGetProtocolFromType(t *testing.T) {
	tests := []struct {
		name     string
		input    int32
		expected string
	}{
		{"SOCK_STREAM", 1, "type=SOCK_STREAM"},
		{"SOCK_DGRAM", 2, "type=SOCK_DGRAM"},
		{"SOCK_RAW", 3, "type=SOCK_RAW"},
		{"SOCK_RDM", 4, "type=SOCK_RDM"},
		{"SOCK_SEQPACKET", 5, "type=SOCK_SEQPACKET"},
		{"SOCK_DCCP", 6, "type=SOCK_DCCP"},
		{"SOCK_PACKET", 10, "type=SOCK_PACKET"},
		{"unknown", 99, "99"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetProtocolFromType(tt.input)
			if got != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestFetchProtocol(t *testing.T) {
	tests := []struct {
		name     string
		resource string
		expected string
	}{
		{"explicit TCP", "protocol=TCP", "tcp"},
		{"explicit UDP", "protocol=UDP", "udp"},
		{"explicit ICMP", "protocol=ICMP", "icmp"},
		{"explicit IPv6-ICMP", "protocol=IPv6-ICMP", "icmpv6"},
		{"explicit SCTP", "protocol=SCTP", "sctp"},
		{"SOCK_STREAM", "type=SOCK_STREAM", "stream"},
		{"SOCK_DGRAM", "type=SOCK_DGRAM", "dgram"},
		{"SOCK_RAW", "type=SOCK_RAW", "raw"},
		{"SOCK_RDM", "type=SOCK_RDM", "rdm"},
		{"SOCK_SEQPACKET", "type=SOCK_SEQPACKET", "seqpacket"},
		{"SOCK_DCCP", "type=SOCK_DCCP", "dccp"},
		{"SOCK_PACKET", "type=SOCK_PACKET", "packet"},
		{"HOPOPT+STREAM", "protocol=HOPOPT type=SOCK_STREAM", "tcp"},
		{"HOPOPT+DGRAM", "protocol=HOPOPT type=SOCK_DGRAM", "udp"},
		{"unknown resource", "unknown/resource", "unknown/resource"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fetchProtocol(tt.resource)
			if got != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestGetOperationAndCapabilityFromName(t *testing.T) {
	tests := []struct {
		name           string
		capName        string
		expectedOp     string
		expectedCap    string
	}{
		{"net_raw", "net_raw", "Network", "raw"},
		{"NET_RAW uppercase", "NET_RAW", "Network", "raw"},
		{"unknown capability", "cap_sys_admin", "", "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			op, cap := getOperationAndCapabilityFromName(tt.capName)
			if op != tt.expectedOp || cap != tt.expectedCap {
				t.Errorf("expected (%q, %q), got (%q, %q)", tt.expectedOp, tt.expectedCap, op, cap)
			}
		})
	}
}

func TestParseDeviceClass(t *testing.T) {
	tests := []struct {
		name     string
		class    string
		expected string
	}{
		{"decimal audio", "1", "AUDIO"},
		{"decimal HID", "3", "HID"},
		{"decimal mass storage", "8", "MASS-STORAGE"},
		{"decimal hub", "9", "HUB"},
		{"decimal video", "14", "VIDEO"},
		{"decimal vendor specific", "255", "VENDOR-SPECIFIC"},
		{"hex audio", "0x01", "AUDIO"},
		{"hex HID", "0x03", "HID"},
		{"hex mass storage", "0x08", "MASS-STORAGE"},
		{"unknown decimal", "99", "99"},
		{"unknown hex", "0xFF", "255"},
		{"non-numeric", "unknown", "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseDeviceClass(tt.class)
			if got != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestGetDeviceResource(t *testing.T) {
	tests := []struct {
		name      string
		class     string
		subClass  *int32
		protocol  *int32
		level     *int32
		expected  string
	}{
		{
			name:     "full USB HID with level",
			class:    "3",
			subClass: ptr.To(int32(1)),
			protocol: ptr.To(int32(2)),
			level:    ptr.To(int32(3)),
			expected: "USB HID_1_2 3",
		},
		{
			name:     "USB mass storage wildcard",
			class:    "8",
			subClass: nil,
			protocol: nil,
			level:    nil,
			expected: "USB MASS-STORAGE_*_*",
		},
		{
			name:     "USB HUB with subclass only",
			class:    "9",
			subClass: ptr.To(int32(0)),
			protocol: nil,
			level:    nil,
			expected: "USB HUB_0_*",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getDeviceResource(tt.class, tt.subClass, tt.protocol, tt.level)
			if got != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestGetDirectoryPart(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected string
	}{
		{"absolute path", "/usr/bin/bash", "/usr/bin/"},
		{"deep absolute path", "/var/log/syslog", "/var/log/"},
		{"relative path", "bin/bash", "__not_absolute_path__"},
		{"root path", "/bin", "/"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getDirectoryPart(tt.path)
			if got != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestSetLogFields(t *testing.T) {
	tests := []struct {
		name              string
		existAllowPolicy  bool
		defaultPosture    string
		result            string
		visibility        bool
		containerEvent    bool
		networkfwEvent    bool
		expectedReturn    bool
		expectedType      string
		expectedAction    string
		expectedEnforcer  string
	}{
		{
			name:             "audit posture + passed result",
			existAllowPolicy: true,
			defaultPosture:   "audit",
			result:           "Passed",
			visibility:       false,
			containerEvent:   true,
			expectedReturn:   true,
			expectedType:     "MatchedPolicy",
			expectedAction:   "Audit",
			expectedEnforcer: "eBPF Monitor",
		},
		{
			name:             "block posture + non-passed result",
			existAllowPolicy: true,
			defaultPosture:   "block",
			result:           "Permission denied",
			visibility:       false,
			containerEvent:   true,
			expectedReturn:   true,
			expectedType:     "MatchedPolicy",
			expectedAction:   "Block",
			expectedEnforcer: "eBPF Monitor",
		},
		{
			name:             "block posture + passed result (no match)",
			existAllowPolicy: true,
			defaultPosture:   "block",
			result:           "Passed",
			visibility:       false,
			containerEvent:   true,
			expectedReturn:   true,
			expectedType:     "ContainerLog",
			expectedAction:   "", // unchanged
			expectedEnforcer: "", // unchanged
		},
		{
			name:             "audit posture + non-passed result (no match)",
			existAllowPolicy: true,
			defaultPosture:   "audit",
			result:           "Permission denied",
			visibility:       false,
			containerEvent:   true,
			expectedReturn:   true,
			expectedType:     "ContainerLog",
			expectedAction:   "",
			expectedEnforcer: "",
		},
		{
			name:             "no allow policy + container event",
			existAllowPolicy: false,
			defaultPosture:   "",
			result:           "Passed",
			visibility:       false,
			containerEvent:   true,
			expectedReturn:   true,
			expectedType:     "ContainerLog",
			expectedAction:   "",
			expectedEnforcer: "",
		},
		{
			name:             "no allow policy + host event + visibility enabled",
			existAllowPolicy: false,
			defaultPosture:   "",
			result:           "Passed",
			visibility:       true,
			containerEvent:   false,
			expectedReturn:   true,
			expectedType:     "HostLog",
			expectedAction:   "",
			expectedEnforcer: "",
		},
		{
			name:             "no allow policy + host event + visibility disabled",
			existAllowPolicy: false,
			defaultPosture:   "",
			result:           "Passed",
			visibility:       false,
			containerEvent:   false,
			expectedReturn:   false,
			expectedType:     "HostLog",
			expectedAction:   "",
			expectedEnforcer: "",
		},
		{
			name:             "audit posture + networkfw event",
			existAllowPolicy: true,
			defaultPosture:   "audit",
			result:           "Passed",
			visibility:       false,
			containerEvent:   false,
			networkfwEvent:   true,
			expectedReturn:   true,
			expectedType:     "MatchedNetworkPolicy",
			expectedAction:   "Audit",
			expectedEnforcer: "NetworkPolicyEnforcer",
		},
		{
			name:             "block posture + host event",
			existAllowPolicy: true,
			defaultPosture:   "block",
			result:           "Permission denied",
			visibility:       false,
			containerEvent:   false,
			networkfwEvent:   false,
			expectedReturn:   true,
			expectedType:     "MatchedHostPolicy",
			expectedAction:   "Block",
			expectedEnforcer: "eBPF Monitor",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := &tp.Log{
				Result: tt.result,
			}
			got := setLogFields(log, tt.existAllowPolicy, tt.defaultPosture, tt.visibility, tt.containerEvent, tt.networkfwEvent)
			if got != tt.expectedReturn {
				t.Errorf("expected return %v, got %v", tt.expectedReturn, got)
			}
			if tt.expectedReturn && tt.expectedType != "" && log.Type != tt.expectedType {
				t.Errorf("expected Type %q, got %q", tt.expectedType, log.Type)
			}
			if tt.expectedAction != "" && log.Action != tt.expectedAction {
				t.Errorf("expected Action %q, got %q", tt.expectedAction, log.Action)
			}
			if tt.expectedEnforcer != "" && log.Enforcer != tt.expectedEnforcer {
				t.Errorf("expected Enforcer %q, got %q", tt.expectedEnforcer, log.Enforcer)
			}
			if tt.expectedReturn && log.PolicyName != "DefaultPosture" && (tt.existAllowPolicy && tt.defaultPosture != "") {
				t.Errorf("expected PolicyName 'DefaultPosture', got %q", log.PolicyName)
			}
		})
	}
}

func TestMatchResources(t *testing.T) {
	t.Run("File exact path match", func(t *testing.T) {
		log := tp.Log{
			Resource:    "/etc/passwd",
			ProcessName: "/usr/bin/cat",
		}
		secPolicy := tp.MatchPolicy{
			Operation:    "File",
			ResourceType: "Path",
			Resource:     "/etc/passwd",
		}
		if !matchResources(secPolicy, log) {
			t.Error("expected file path match")
		}
	})

	t.Run("File no match for Process operation policy", func(t *testing.T) {
		log := tp.Log{
			Resource:    "/etc/passwd",
			ProcessName: "/usr/bin/cat",
		}
		secPolicy := tp.MatchPolicy{
			Operation:    "Process",
			ResourceType: "Path",
			Resource:     "/etc/passwd",
		}
		if matchResources(secPolicy, log) {
			t.Error("expected no match when policy is Process but log resource is a file")
		}
	})

	t.Run("Process exact path match", func(t *testing.T) {
		log := tp.Log{
			Resource:    "/bin/ls",
			ProcessName: "/usr/bin/cat",
		}
		secPolicy := tp.MatchPolicy{
			Operation:    "Process",
			ResourceType: "Path",
			Resource:     "/usr/bin/cat",
		}
		if !matchResources(secPolicy, log) {
			t.Error("expected process path match")
		}
	})

	t.Run("Directory non-recursive match", func(t *testing.T) {
		log := tp.Log{
			Resource:    "/usr/bin/ls",
			ProcessName: "/usr/bin/ls",
		}
		secPolicy := tp.MatchPolicy{
			Operation:    "Process",
			ResourceType: "Directory",
			Resource:     "/usr/bin/",
			Recursive:    false,
		}
		if !matchResources(secPolicy, log) {
			t.Error("expected directory non-recursive match")
		}
	})

	t.Run("Directory recursive match for deeper path", func(t *testing.T) {
		log := tp.Log{
			Resource:    "/usr/local/bin/mytool",
			ProcessName: "/usr/local/bin/mytool",
		}
		secPolicy := tp.MatchPolicy{
			Operation:    "Process",
			ResourceType: "Directory",
			Resource:     "/usr/",
			Recursive:    true,
		}
		if !matchResources(secPolicy, log) {
			t.Error("expected recursive directory match for deeper path")
		}
	})

	t.Run("Directory non-recursive no match for deeper path", func(t *testing.T) {
		log := tp.Log{
			Resource:    "/usr/local/bin/mytool",
			ProcessName: "/usr/local/bin/mytool",
		}
		secPolicy := tp.MatchPolicy{
			Operation:    "Process",
			ResourceType: "Directory",
			Resource:     "/usr/",
			Recursive:    false,
		}
		if matchResources(secPolicy, log) {
			t.Error("expected no match for non-recursive deeper directory")
		}
	})

	t.Run("File directory match", func(t *testing.T) {
		log := tp.Log{
			Resource:    "/etc/conf.d/myapp.conf",
			ProcessName: "/usr/bin/editor",
		}
		secPolicy := tp.MatchPolicy{
			Operation:    "File",
			ResourceType: "Directory",
			Resource:     "/etc/conf.d/",
			Recursive:    false,
		}
		if !matchResources(secPolicy, log) {
			t.Error("expected file directory match")
		}
	})

	t.Run("no match for unknown operation", func(t *testing.T) {
		log := tp.Log{
			Resource:    "/tmp/test",
			ProcessName: "/bin/test",
		}
		secPolicy := tp.MatchPolicy{
			Operation:    "Network",
			ResourceType: "Path",
			Resource:     "/tmp/test",
		}
		if matchResources(secPolicy, log) {
			t.Error("expected no match for Network operation")
		}
	})
}
