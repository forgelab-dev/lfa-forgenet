// This is a generated file - do not edit.
//
// Generated from forgenet/v1/telemetry.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:async' as $async;
import 'dart:core' as $core;

import 'package:grpc/service_api.dart' as $grpc;
import 'package:protobuf/protobuf.dart' as $pb;

import 'telemetry.pb.dart' as $0;

export 'telemetry.pb.dart';

/// TelemetryService active et désactive la télémétrie opt-in (ADR-0017).
/// Réservé aux administrateurs ; chaque changement est noté au journal
/// d'audit.
@$pb.GrpcServiceName('forgenet.v1.TelemetryService')
class TelemetryServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  TelemetryServiceClient(super.channel, {super.options, super.interceptors});

  /// GetTelemetryStatus dit si la télémétrie est activée, et montre le
  /// message exact et son destinataire.
  $grpc.ResponseFuture<$0.GetTelemetryStatusResponse> getTelemetryStatus(
    $0.GetTelemetryStatusRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getTelemetryStatus, request, options: options);
  }

  /// EnableTelemetry l'active et tire l'identifiant ; déjà activée, rien ne
  /// change.
  $grpc.ResponseFuture<$0.EnableTelemetryResponse> enableTelemetry(
    $0.EnableTelemetryRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$enableTelemetry, request, options: options);
  }

  /// DisableTelemetry la désactive tout de suite, efface l'identifiant et
  /// demande son effacement au point de collecte.
  $grpc.ResponseFuture<$0.DisableTelemetryResponse> disableTelemetry(
    $0.DisableTelemetryRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$disableTelemetry, request, options: options);
  }

  // method descriptors

  static final _$getTelemetryStatus = $grpc.ClientMethod<
          $0.GetTelemetryStatusRequest, $0.GetTelemetryStatusResponse>(
      '/forgenet.v1.TelemetryService/GetTelemetryStatus',
      ($0.GetTelemetryStatusRequest value) => value.writeToBuffer(),
      $0.GetTelemetryStatusResponse.fromBuffer);
  static final _$enableTelemetry =
      $grpc.ClientMethod<$0.EnableTelemetryRequest, $0.EnableTelemetryResponse>(
          '/forgenet.v1.TelemetryService/EnableTelemetry',
          ($0.EnableTelemetryRequest value) => value.writeToBuffer(),
          $0.EnableTelemetryResponse.fromBuffer);
  static final _$disableTelemetry = $grpc.ClientMethod<
          $0.DisableTelemetryRequest, $0.DisableTelemetryResponse>(
      '/forgenet.v1.TelemetryService/DisableTelemetry',
      ($0.DisableTelemetryRequest value) => value.writeToBuffer(),
      $0.DisableTelemetryResponse.fromBuffer);
}

@$pb.GrpcServiceName('forgenet.v1.TelemetryService')
abstract class TelemetryServiceBase extends $grpc.Service {
  $core.String get $name => 'forgenet.v1.TelemetryService';

  TelemetryServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.GetTelemetryStatusRequest,
            $0.GetTelemetryStatusResponse>(
        'GetTelemetryStatus',
        getTelemetryStatus_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.GetTelemetryStatusRequest.fromBuffer(value),
        ($0.GetTelemetryStatusResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.EnableTelemetryRequest,
            $0.EnableTelemetryResponse>(
        'EnableTelemetry',
        enableTelemetry_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.EnableTelemetryRequest.fromBuffer(value),
        ($0.EnableTelemetryResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DisableTelemetryRequest,
            $0.DisableTelemetryResponse>(
        'DisableTelemetry',
        disableTelemetry_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DisableTelemetryRequest.fromBuffer(value),
        ($0.DisableTelemetryResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.GetTelemetryStatusResponse> getTelemetryStatus_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetTelemetryStatusRequest> $request) async {
    return getTelemetryStatus($call, await $request);
  }

  $async.Future<$0.GetTelemetryStatusResponse> getTelemetryStatus(
      $grpc.ServiceCall call, $0.GetTelemetryStatusRequest request);

  $async.Future<$0.EnableTelemetryResponse> enableTelemetry_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.EnableTelemetryRequest> $request) async {
    return enableTelemetry($call, await $request);
  }

  $async.Future<$0.EnableTelemetryResponse> enableTelemetry(
      $grpc.ServiceCall call, $0.EnableTelemetryRequest request);

  $async.Future<$0.DisableTelemetryResponse> disableTelemetry_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.DisableTelemetryRequest> $request) async {
    return disableTelemetry($call, await $request);
  }

  $async.Future<$0.DisableTelemetryResponse> disableTelemetry(
      $grpc.ServiceCall call, $0.DisableTelemetryRequest request);
}
