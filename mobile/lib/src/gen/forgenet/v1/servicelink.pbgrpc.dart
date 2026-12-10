// This is a generated file - do not edit.
//
// Generated from forgenet/v1/servicelink.proto.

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

import 'servicelink.pb.dart' as $0;

export 'servicelink.pb.dart';

/// ServiceLinkService relie des applications aux bases installées depuis le
/// Marketplace (ADR-0018). Rien n'entre sur le réseau d'une base sans ce geste
/// de l'administrateur ; chaque ajout et chaque retrait est inscrit au journal
/// d'audit. Réservé aux administrateurs, comme les déploiements.
@$pb.GrpcServiceName('forgenet.v1.ServiceLinkService')
class ServiceLinkServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  ServiceLinkServiceClient(super.channel, {super.options, super.interceptors});

  /// ListServiceLinks liste les liaisons, d'un projet ou de toutes.
  $grpc.ResponseFuture<$0.ListServiceLinksResponse> listServiceLinks(
    $0.ListServiceLinksRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listServiceLinks, request, options: options);
  }

  /// AddServiceLink relie le service d'une application à une base. Un nom mal
  /// formé, ou une application reliée à elle-même, répond INVALID_ARGUMENT ;
  /// un projet qui n'est pas une base joignable, FAILED_PRECONDITION ; un
  /// service sans conteneur, NOT_FOUND ; une liaison qui existe déjà,
  /// ALREADY_EXISTS ; une réserve d'adresses de Docker épuisée,
  /// RESOURCE_EXHAUSTED.
  $grpc.ResponseFuture<$0.AddServiceLinkResponse> addServiceLink(
    $0.AddServiceLinkRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$addServiceLink, request, options: options);
  }

  /// RemoveServiceLink délie : le service quitte le réseau de la base avant
  /// que la liaison ne soit effacée. Une liaison inconnue répond NOT_FOUND.
  $grpc.ResponseFuture<$0.RemoveServiceLinkResponse> removeServiceLink(
    $0.RemoveServiceLinkRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$removeServiceLink, request, options: options);
  }

  // method descriptors

  static final _$listServiceLinks = $grpc.ClientMethod<
          $0.ListServiceLinksRequest, $0.ListServiceLinksResponse>(
      '/forgenet.v1.ServiceLinkService/ListServiceLinks',
      ($0.ListServiceLinksRequest value) => value.writeToBuffer(),
      $0.ListServiceLinksResponse.fromBuffer);
  static final _$addServiceLink =
      $grpc.ClientMethod<$0.AddServiceLinkRequest, $0.AddServiceLinkResponse>(
          '/forgenet.v1.ServiceLinkService/AddServiceLink',
          ($0.AddServiceLinkRequest value) => value.writeToBuffer(),
          $0.AddServiceLinkResponse.fromBuffer);
  static final _$removeServiceLink = $grpc.ClientMethod<
          $0.RemoveServiceLinkRequest, $0.RemoveServiceLinkResponse>(
      '/forgenet.v1.ServiceLinkService/RemoveServiceLink',
      ($0.RemoveServiceLinkRequest value) => value.writeToBuffer(),
      $0.RemoveServiceLinkResponse.fromBuffer);
}

@$pb.GrpcServiceName('forgenet.v1.ServiceLinkService')
abstract class ServiceLinkServiceBase extends $grpc.Service {
  $core.String get $name => 'forgenet.v1.ServiceLinkService';

  ServiceLinkServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.ListServiceLinksRequest,
            $0.ListServiceLinksResponse>(
        'ListServiceLinks',
        listServiceLinks_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListServiceLinksRequest.fromBuffer(value),
        ($0.ListServiceLinksResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.AddServiceLinkRequest,
            $0.AddServiceLinkResponse>(
        'AddServiceLink',
        addServiceLink_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.AddServiceLinkRequest.fromBuffer(value),
        ($0.AddServiceLinkResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RemoveServiceLinkRequest,
            $0.RemoveServiceLinkResponse>(
        'RemoveServiceLink',
        removeServiceLink_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RemoveServiceLinkRequest.fromBuffer(value),
        ($0.RemoveServiceLinkResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.ListServiceLinksResponse> listServiceLinks_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListServiceLinksRequest> $request) async {
    return listServiceLinks($call, await $request);
  }

  $async.Future<$0.ListServiceLinksResponse> listServiceLinks(
      $grpc.ServiceCall call, $0.ListServiceLinksRequest request);

  $async.Future<$0.AddServiceLinkResponse> addServiceLink_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.AddServiceLinkRequest> $request) async {
    return addServiceLink($call, await $request);
  }

  $async.Future<$0.AddServiceLinkResponse> addServiceLink(
      $grpc.ServiceCall call, $0.AddServiceLinkRequest request);

  $async.Future<$0.RemoveServiceLinkResponse> removeServiceLink_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RemoveServiceLinkRequest> $request) async {
    return removeServiceLink($call, await $request);
  }

  $async.Future<$0.RemoveServiceLinkResponse> removeServiceLink(
      $grpc.ServiceCall call, $0.RemoveServiceLinkRequest request);
}
