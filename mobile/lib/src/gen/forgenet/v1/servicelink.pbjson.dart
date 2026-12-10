// This is a generated file - do not edit.
//
// Generated from forgenet/v1/servicelink.proto.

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

@$core.Deprecated('Use serviceLinkDescriptor instead')
const ServiceLink$json = {
  '1': 'ServiceLink',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {
      '1': 'database_project_id',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'databaseProjectId'
    },
    {'1': 'app_project_id', '3': 3, '4': 1, '5': 9, '10': 'appProjectId'},
    {'1': 'app_service', '3': 4, '4': 1, '5': 9, '10': 'appService'},
    {'1': 'addresses', '3': 5, '4': 3, '5': 9, '10': 'addresses'},
    {'1': 'created_by', '3': 6, '4': 1, '5': 9, '10': 'createdBy'},
    {
      '1': 'created_at',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
  ],
};

/// Descriptor for `ServiceLink`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List serviceLinkDescriptor = $convert.base64Decode(
    'CgtTZXJ2aWNlTGluaxIOCgJpZBgBIAEoCVICaWQSLgoTZGF0YWJhc2VfcHJvamVjdF9pZBgCIA'
    'EoCVIRZGF0YWJhc2VQcm9qZWN0SWQSJAoOYXBwX3Byb2plY3RfaWQYAyABKAlSDGFwcFByb2pl'
    'Y3RJZBIfCgthcHBfc2VydmljZRgEIAEoCVIKYXBwU2VydmljZRIcCglhZGRyZXNzZXMYBSADKA'
    'lSCWFkZHJlc3NlcxIdCgpjcmVhdGVkX2J5GAYgASgJUgljcmVhdGVkQnkSOQoKY3JlYXRlZF9h'
    'dBgHIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCWNyZWF0ZWRBdA==');

@$core.Deprecated('Use listServiceLinksRequestDescriptor instead')
const ListServiceLinksRequest$json = {
  '1': 'ListServiceLinksRequest',
  '2': [
    {'1': 'project_id', '3': 1, '4': 1, '5': 9, '10': 'projectId'},
  ],
};

/// Descriptor for `ListServiceLinksRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listServiceLinksRequestDescriptor =
    $convert.base64Decode(
        'ChdMaXN0U2VydmljZUxpbmtzUmVxdWVzdBIdCgpwcm9qZWN0X2lkGAEgASgJUglwcm9qZWN0SW'
        'Q=');

@$core.Deprecated('Use listServiceLinksResponseDescriptor instead')
const ListServiceLinksResponse$json = {
  '1': 'ListServiceLinksResponse',
  '2': [
    {
      '1': 'links',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.forgenet.v1.ServiceLink',
      '10': 'links'
    },
  ],
};

/// Descriptor for `ListServiceLinksResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listServiceLinksResponseDescriptor =
    $convert.base64Decode(
        'ChhMaXN0U2VydmljZUxpbmtzUmVzcG9uc2USLgoFbGlua3MYASADKAsyGC5mb3JnZW5ldC52MS'
        '5TZXJ2aWNlTGlua1IFbGlua3M=');

@$core.Deprecated('Use addServiceLinkRequestDescriptor instead')
const AddServiceLinkRequest$json = {
  '1': 'AddServiceLinkRequest',
  '2': [
    {
      '1': 'database_project_id',
      '3': 1,
      '4': 1,
      '5': 9,
      '10': 'databaseProjectId'
    },
    {'1': 'app_project_id', '3': 2, '4': 1, '5': 9, '10': 'appProjectId'},
    {'1': 'app_service', '3': 3, '4': 1, '5': 9, '10': 'appService'},
  ],
};

/// Descriptor for `AddServiceLinkRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List addServiceLinkRequestDescriptor = $convert.base64Decode(
    'ChVBZGRTZXJ2aWNlTGlua1JlcXVlc3QSLgoTZGF0YWJhc2VfcHJvamVjdF9pZBgBIAEoCVIRZG'
    'F0YWJhc2VQcm9qZWN0SWQSJAoOYXBwX3Byb2plY3RfaWQYAiABKAlSDGFwcFByb2plY3RJZBIf'
    'CgthcHBfc2VydmljZRgDIAEoCVIKYXBwU2VydmljZQ==');

@$core.Deprecated('Use addServiceLinkResponseDescriptor instead')
const AddServiceLinkResponse$json = {
  '1': 'AddServiceLinkResponse',
  '2': [
    {
      '1': 'link',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.forgenet.v1.ServiceLink',
      '10': 'link'
    },
  ],
};

/// Descriptor for `AddServiceLinkResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List addServiceLinkResponseDescriptor =
    $convert.base64Decode(
        'ChZBZGRTZXJ2aWNlTGlua1Jlc3BvbnNlEiwKBGxpbmsYASABKAsyGC5mb3JnZW5ldC52MS5TZX'
        'J2aWNlTGlua1IEbGluaw==');

@$core.Deprecated('Use removeServiceLinkRequestDescriptor instead')
const RemoveServiceLinkRequest$json = {
  '1': 'RemoveServiceLinkRequest',
  '2': [
    {'1': 'link_id', '3': 1, '4': 1, '5': 9, '10': 'linkId'},
  ],
};

/// Descriptor for `RemoveServiceLinkRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List removeServiceLinkRequestDescriptor =
    $convert.base64Decode(
        'ChhSZW1vdmVTZXJ2aWNlTGlua1JlcXVlc3QSFwoHbGlua19pZBgBIAEoCVIGbGlua0lk');

@$core.Deprecated('Use removeServiceLinkResponseDescriptor instead')
const RemoveServiceLinkResponse$json = {
  '1': 'RemoveServiceLinkResponse',
};

/// Descriptor for `RemoveServiceLinkResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List removeServiceLinkResponseDescriptor =
    $convert.base64Decode('ChlSZW1vdmVTZXJ2aWNlTGlua1Jlc3BvbnNl');
