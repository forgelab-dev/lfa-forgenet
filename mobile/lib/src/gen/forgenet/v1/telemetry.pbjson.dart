// This is a generated file - do not edit.
//
// Generated from forgenet/v1/telemetry.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports
// ignore_for_file: unused_import

import 'dart:convert' as $convert;
import 'dart:core' as $core;
import 'dart:typed_data' as $typed_data;

@$core.Deprecated('Use telemetryMessageDescriptor instead')
const TelemetryMessage$json = {
  '1': 'TelemetryMessage',
  '2': [
    {'1': 'schema', '3': 1, '4': 1, '5': 5, '10': 'schema'},
    {'1': 'id', '3': 2, '4': 1, '5': 9, '10': 'id'},
    {'1': 'version', '3': 3, '4': 1, '5': 9, '10': 'version'},
    {'1': 'arch', '3': 4, '4': 1, '5': 9, '10': 'arch'},
  ],
};

/// Descriptor for `TelemetryMessage`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List telemetryMessageDescriptor = $convert.base64Decode(
    'ChBUZWxlbWV0cnlNZXNzYWdlEhYKBnNjaGVtYRgBIAEoBVIGc2NoZW1hEg4KAmlkGAIgASgJUg'
    'JpZBIYCgd2ZXJzaW9uGAMgASgJUgd2ZXJzaW9uEhIKBGFyY2gYBCABKAlSBGFyY2g=');

@$core.Deprecated('Use getTelemetryStatusRequestDescriptor instead')
const GetTelemetryStatusRequest$json = {
  '1': 'GetTelemetryStatusRequest',
};

/// Descriptor for `GetTelemetryStatusRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getTelemetryStatusRequestDescriptor =
    $convert.base64Decode('ChlHZXRUZWxlbWV0cnlTdGF0dXNSZXF1ZXN0');

@$core.Deprecated('Use getTelemetryStatusResponseDescriptor instead')
const GetTelemetryStatusResponse$json = {
  '1': 'GetTelemetryStatusResponse',
  '2': [
    {'1': 'enabled', '3': 1, '4': 1, '5': 8, '10': 'enabled'},
    {
      '1': 'message',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.forgenet.v1.TelemetryMessage',
      '10': 'message'
    },
    {'1': 'endpoint', '3': 3, '4': 1, '5': 9, '10': 'endpoint'},
    {
      '1': 'enabled_at',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'enabledAt'
    },
    {
      '1': 'last_sent_at',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'lastSentAt'
    },
  ],
};

/// Descriptor for `GetTelemetryStatusResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getTelemetryStatusResponseDescriptor = $convert.base64Decode(
    'ChpHZXRUZWxlbWV0cnlTdGF0dXNSZXNwb25zZRIYCgdlbmFibGVkGAEgASgIUgdlbmFibGVkEj'
    'cKB21lc3NhZ2UYAiABKAsyHS5mb3JnZW5ldC52MS5UZWxlbWV0cnlNZXNzYWdlUgdtZXNzYWdl'
    'EhoKCGVuZHBvaW50GAMgASgJUghlbmRwb2ludBI5CgplbmFibGVkX2F0GAQgASgLMhouZ29vZ2'
    'xlLnByb3RvYnVmLlRpbWVzdGFtcFIJZW5hYmxlZEF0EjwKDGxhc3Rfc2VudF9hdBgFIAEoCzIa'
    'Lmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCmxhc3RTZW50QXQ=');

@$core.Deprecated('Use enableTelemetryRequestDescriptor instead')
const EnableTelemetryRequest$json = {
  '1': 'EnableTelemetryRequest',
};

/// Descriptor for `EnableTelemetryRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List enableTelemetryRequestDescriptor =
    $convert.base64Decode('ChZFbmFibGVUZWxlbWV0cnlSZXF1ZXN0');

@$core.Deprecated('Use enableTelemetryResponseDescriptor instead')
const EnableTelemetryResponse$json = {
  '1': 'EnableTelemetryResponse',
  '2': [
    {
      '1': 'status',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.forgenet.v1.GetTelemetryStatusResponse',
      '10': 'status'
    },
  ],
};

/// Descriptor for `EnableTelemetryResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List enableTelemetryResponseDescriptor =
    $convert.base64Decode(
        'ChdFbmFibGVUZWxlbWV0cnlSZXNwb25zZRI/CgZzdGF0dXMYASABKAsyJy5mb3JnZW5ldC52MS'
        '5HZXRUZWxlbWV0cnlTdGF0dXNSZXNwb25zZVIGc3RhdHVz');

@$core.Deprecated('Use disableTelemetryRequestDescriptor instead')
const DisableTelemetryRequest$json = {
  '1': 'DisableTelemetryRequest',
};

/// Descriptor for `DisableTelemetryRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List disableTelemetryRequestDescriptor =
    $convert.base64Decode('ChdEaXNhYmxlVGVsZW1ldHJ5UmVxdWVzdA==');

@$core.Deprecated('Use disableTelemetryResponseDescriptor instead')
const DisableTelemetryResponse$json = {
  '1': 'DisableTelemetryResponse',
  '2': [
    {
      '1': 'status',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.forgenet.v1.GetTelemetryStatusResponse',
      '10': 'status'
    },
    {'1': 'forgotten', '3': 2, '4': 1, '5': 8, '10': 'forgotten'},
  ],
};

/// Descriptor for `DisableTelemetryResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List disableTelemetryResponseDescriptor = $convert.base64Decode(
    'ChhEaXNhYmxlVGVsZW1ldHJ5UmVzcG9uc2USPwoGc3RhdHVzGAEgASgLMicuZm9yZ2VuZXQudj'
    'EuR2V0VGVsZW1ldHJ5U3RhdHVzUmVzcG9uc2VSBnN0YXR1cxIcCglmb3Jnb3R0ZW4YAiABKAhS'
    'CWZvcmdvdHRlbg==');
