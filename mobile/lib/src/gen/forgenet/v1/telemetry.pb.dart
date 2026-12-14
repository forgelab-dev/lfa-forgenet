// This is a generated file - do not edit.
//
// Generated from forgenet/v1/telemetry.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as $1;

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

/// TelemetryMessage est le message exact que la télémétrie envoie une fois
/// par jour (ADR-0017), et rien d'autre.
class TelemetryMessage extends $pb.GeneratedMessage {
  factory TelemetryMessage({
    $core.int? schema,
    $core.String? id,
    $core.String? version,
    $core.String? arch,
  }) {
    final result = TelemetryMessage._();
    if (schema != null) result.schema = schema;
    if (id != null) result.id = id;
    if (version != null) result.version = version;
    if (arch != null) result.arch = arch;
    return result;
  }

  TelemetryMessage._();

  factory TelemetryMessage.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TelemetryMessage()..mergeFromBuffer(data, registry);
  factory TelemetryMessage.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TelemetryMessage()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TelemetryMessage',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'forgenet.v1'),
      createEmptyInstance: TelemetryMessage.$_createMessage)
    ..aI(1, _omitFieldNames ? '' : 'schema')
    ..aOS(2, _omitFieldNames ? '' : 'id')
    ..aOS(3, _omitFieldNames ? '' : 'version')
    ..aOS(4, _omitFieldNames ? '' : 'arch')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TelemetryMessage clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TelemetryMessage copyWith(void Function(TelemetryMessage) updates) =>
      super.copyWith((message) => updates(message as TelemetryMessage))
          as TelemetryMessage;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use TelemetryMessage() / TelemetryMessage.new instead')
  static TelemetryMessage create() => TelemetryMessage._();
  static $pb.GeneratedMessage $_createMessage() => TelemetryMessage._();
  @$core.override
  TelemetryMessage createEmptyInstance() => TelemetryMessage._();
  @$core.pragma('dart2js:noInline')
  static TelemetryMessage getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<TelemetryMessage>(
          TelemetryMessage.$_createMessage);
  static TelemetryMessage? _defaultInstance;

  @$pb.TagNumber(1)
  $core.int get schema => $_getIZ(0);
  @$pb.TagNumber(1)
  set schema($core.int value) => $_setSignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSchema() => $_has(0);
  @$pb.TagNumber(1)
  void clearSchema() => $_clearField(1);

  /// Identifiant tiré au hasard à l'activation ; vide tant que la télémétrie
  /// est désactivée.
  @$pb.TagNumber(2)
  $core.String get id => $_getSZ(1);
  @$pb.TagNumber(2)
  set id($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasId() => $_has(1);
  @$pb.TagNumber(2)
  void clearId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get version => $_getSZ(2);
  @$pb.TagNumber(3)
  set version($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasVersion() => $_has(2);
  @$pb.TagNumber(3)
  void clearVersion() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get arch => $_getSZ(3);
  @$pb.TagNumber(4)
  set arch($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasArch() => $_has(3);
  @$pb.TagNumber(4)
  void clearArch() => $_clearField(4);
}

class GetTelemetryStatusRequest extends $pb.GeneratedMessage {
  factory GetTelemetryStatusRequest() => GetTelemetryStatusRequest._();

  GetTelemetryStatusRequest._();

  factory GetTelemetryStatusRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetTelemetryStatusRequest()..mergeFromBuffer(data, registry);
  factory GetTelemetryStatusRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetTelemetryStatusRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetTelemetryStatusRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'forgenet.v1'),
      createEmptyInstance: GetTelemetryStatusRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetTelemetryStatusRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetTelemetryStatusRequest copyWith(
          void Function(GetTelemetryStatusRequest) updates) =>
      super.copyWith((message) => updates(message as GetTelemetryStatusRequest))
          as GetTelemetryStatusRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetTelemetryStatusRequest() / GetTelemetryStatusRequest.new instead')
  static GetTelemetryStatusRequest create() => GetTelemetryStatusRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetTelemetryStatusRequest._();
  @$core.override
  GetTelemetryStatusRequest createEmptyInstance() =>
      GetTelemetryStatusRequest._();
  @$core.pragma('dart2js:noInline')
  static GetTelemetryStatusRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetTelemetryStatusRequest>(
          GetTelemetryStatusRequest.$_createMessage);
  static GetTelemetryStatusRequest? _defaultInstance;
}

class GetTelemetryStatusResponse extends $pb.GeneratedMessage {
  factory GetTelemetryStatusResponse({
    $core.bool? enabled,
    TelemetryMessage? message,
    $core.String? endpoint,
    $1.Timestamp? enabledAt,
    $1.Timestamp? lastSentAt,
  }) {
    final result = GetTelemetryStatusResponse._();
    if (enabled != null) result.enabled = enabled;
    if (message != null) result.message = message;
    if (endpoint != null) result.endpoint = endpoint;
    if (enabledAt != null) result.enabledAt = enabledAt;
    if (lastSentAt != null) result.lastSentAt = lastSentAt;
    return result;
  }

  GetTelemetryStatusResponse._();

  factory GetTelemetryStatusResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetTelemetryStatusResponse()..mergeFromBuffer(data, registry);
  factory GetTelemetryStatusResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetTelemetryStatusResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetTelemetryStatusResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'forgenet.v1'),
      createEmptyInstance: GetTelemetryStatusResponse.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'enabled')
    ..aOM<TelemetryMessage>(2, _omitFieldNames ? '' : 'message',
        subBuilder: TelemetryMessage.$_createMessage)
    ..aOS(3, _omitFieldNames ? '' : 'endpoint')
    ..aOM<$1.Timestamp>(4, _omitFieldNames ? '' : 'enabledAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(5, _omitFieldNames ? '' : 'lastSentAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetTelemetryStatusResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetTelemetryStatusResponse copyWith(
          void Function(GetTelemetryStatusResponse) updates) =>
      super.copyWith(
              (message) => updates(message as GetTelemetryStatusResponse))
          as GetTelemetryStatusResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetTelemetryStatusResponse() / GetTelemetryStatusResponse.new instead')
  static GetTelemetryStatusResponse create() => GetTelemetryStatusResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetTelemetryStatusResponse._();
  @$core.override
  GetTelemetryStatusResponse createEmptyInstance() =>
      GetTelemetryStatusResponse._();
  @$core.pragma('dart2js:noInline')
  static GetTelemetryStatusResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetTelemetryStatusResponse>(
          GetTelemetryStatusResponse.$_createMessage);
  static GetTelemetryStatusResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get enabled => $_getBF(0);
  @$pb.TagNumber(1)
  set enabled($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEnabled() => $_has(0);
  @$pb.TagNumber(1)
  void clearEnabled() => $_clearField(1);

  /// Le message exact qui part, pour l'afficher avant l'activation.
  @$pb.TagNumber(2)
  TelemetryMessage get message => $_getN(1);
  @$pb.TagNumber(2)
  set message(TelemetryMessage value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasMessage() => $_has(1);
  @$pb.TagNumber(2)
  void clearMessage() => $_clearField(2);
  @$pb.TagNumber(2)
  TelemetryMessage ensureMessage() => $_ensure(1);

  /// Adresse du point de collecte qui reçoit le message.
  @$pb.TagNumber(3)
  $core.String get endpoint => $_getSZ(2);
  @$pb.TagNumber(3)
  set endpoint($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasEndpoint() => $_has(2);
  @$pb.TagNumber(3)
  void clearEndpoint() => $_clearField(3);

  /// Absente tant que la télémétrie est désactivée.
  @$pb.TagNumber(4)
  $1.Timestamp get enabledAt => $_getN(3);
  @$pb.TagNumber(4)
  set enabledAt($1.Timestamp value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasEnabledAt() => $_has(3);
  @$pb.TagNumber(4)
  void clearEnabledAt() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.Timestamp ensureEnabledAt() => $_ensure(3);

  /// Dernier envoi réussi ; absent avant le premier.
  @$pb.TagNumber(5)
  $1.Timestamp get lastSentAt => $_getN(4);
  @$pb.TagNumber(5)
  set lastSentAt($1.Timestamp value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasLastSentAt() => $_has(4);
  @$pb.TagNumber(5)
  void clearLastSentAt() => $_clearField(5);
  @$pb.TagNumber(5)
  $1.Timestamp ensureLastSentAt() => $_ensure(4);
}

class EnableTelemetryRequest extends $pb.GeneratedMessage {
  factory EnableTelemetryRequest() => EnableTelemetryRequest._();

  EnableTelemetryRequest._();

  factory EnableTelemetryRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EnableTelemetryRequest()..mergeFromBuffer(data, registry);
  factory EnableTelemetryRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EnableTelemetryRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'EnableTelemetryRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'forgenet.v1'),
      createEmptyInstance: EnableTelemetryRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EnableTelemetryRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EnableTelemetryRequest copyWith(
          void Function(EnableTelemetryRequest) updates) =>
      super.copyWith((message) => updates(message as EnableTelemetryRequest))
          as EnableTelemetryRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use EnableTelemetryRequest() / EnableTelemetryRequest.new instead')
  static EnableTelemetryRequest create() => EnableTelemetryRequest._();
  static $pb.GeneratedMessage $_createMessage() => EnableTelemetryRequest._();
  @$core.override
  EnableTelemetryRequest createEmptyInstance() => EnableTelemetryRequest._();
  @$core.pragma('dart2js:noInline')
  static EnableTelemetryRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<EnableTelemetryRequest>(
          EnableTelemetryRequest.$_createMessage);
  static EnableTelemetryRequest? _defaultInstance;
}

class EnableTelemetryResponse extends $pb.GeneratedMessage {
  factory EnableTelemetryResponse({
    GetTelemetryStatusResponse? status,
  }) {
    final result = EnableTelemetryResponse._();
    if (status != null) result.status = status;
    return result;
  }

  EnableTelemetryResponse._();

  factory EnableTelemetryResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EnableTelemetryResponse()..mergeFromBuffer(data, registry);
  factory EnableTelemetryResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EnableTelemetryResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'EnableTelemetryResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'forgenet.v1'),
      createEmptyInstance: EnableTelemetryResponse.$_createMessage)
    ..aOM<GetTelemetryStatusResponse>(1, _omitFieldNames ? '' : 'status',
        subBuilder: GetTelemetryStatusResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EnableTelemetryResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EnableTelemetryResponse copyWith(
          void Function(EnableTelemetryResponse) updates) =>
      super.copyWith((message) => updates(message as EnableTelemetryResponse))
          as EnableTelemetryResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use EnableTelemetryResponse() / EnableTelemetryResponse.new instead')
  static EnableTelemetryResponse create() => EnableTelemetryResponse._();
  static $pb.GeneratedMessage $_createMessage() => EnableTelemetryResponse._();
  @$core.override
  EnableTelemetryResponse createEmptyInstance() => EnableTelemetryResponse._();
  @$core.pragma('dart2js:noInline')
  static EnableTelemetryResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<EnableTelemetryResponse>(
          EnableTelemetryResponse.$_createMessage);
  static EnableTelemetryResponse? _defaultInstance;

  @$pb.TagNumber(1)
  GetTelemetryStatusResponse get status => $_getN(0);
  @$pb.TagNumber(1)
  set status(GetTelemetryStatusResponse value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasStatus() => $_has(0);
  @$pb.TagNumber(1)
  void clearStatus() => $_clearField(1);
  @$pb.TagNumber(1)
  GetTelemetryStatusResponse ensureStatus() => $_ensure(0);
}

class DisableTelemetryRequest extends $pb.GeneratedMessage {
  factory DisableTelemetryRequest() => DisableTelemetryRequest._();

  DisableTelemetryRequest._();

  factory DisableTelemetryRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DisableTelemetryRequest()..mergeFromBuffer(data, registry);
  factory DisableTelemetryRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DisableTelemetryRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DisableTelemetryRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'forgenet.v1'),
      createEmptyInstance: DisableTelemetryRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DisableTelemetryRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DisableTelemetryRequest copyWith(
          void Function(DisableTelemetryRequest) updates) =>
      super.copyWith((message) => updates(message as DisableTelemetryRequest))
          as DisableTelemetryRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DisableTelemetryRequest() / DisableTelemetryRequest.new instead')
  static DisableTelemetryRequest create() => DisableTelemetryRequest._();
  static $pb.GeneratedMessage $_createMessage() => DisableTelemetryRequest._();
  @$core.override
  DisableTelemetryRequest createEmptyInstance() => DisableTelemetryRequest._();
  @$core.pragma('dart2js:noInline')
  static DisableTelemetryRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DisableTelemetryRequest>(
          DisableTelemetryRequest.$_createMessage);
  static DisableTelemetryRequest? _defaultInstance;
}

class DisableTelemetryResponse extends $pb.GeneratedMessage {
  factory DisableTelemetryResponse({
    GetTelemetryStatusResponse? status,
    $core.bool? forgotten,
  }) {
    final result = DisableTelemetryResponse._();
    if (status != null) result.status = status;
    if (forgotten != null) result.forgotten = forgotten;
    return result;
  }

  DisableTelemetryResponse._();

  factory DisableTelemetryResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DisableTelemetryResponse()..mergeFromBuffer(data, registry);
  factory DisableTelemetryResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DisableTelemetryResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DisableTelemetryResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'forgenet.v1'),
      createEmptyInstance: DisableTelemetryResponse.$_createMessage)
    ..aOM<GetTelemetryStatusResponse>(1, _omitFieldNames ? '' : 'status',
        subBuilder: GetTelemetryStatusResponse.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'forgotten')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DisableTelemetryResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DisableTelemetryResponse copyWith(
          void Function(DisableTelemetryResponse) updates) =>
      super.copyWith((message) => updates(message as DisableTelemetryResponse))
          as DisableTelemetryResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DisableTelemetryResponse() / DisableTelemetryResponse.new instead')
  static DisableTelemetryResponse create() => DisableTelemetryResponse._();
  static $pb.GeneratedMessage $_createMessage() => DisableTelemetryResponse._();
  @$core.override
  DisableTelemetryResponse createEmptyInstance() =>
      DisableTelemetryResponse._();
  @$core.pragma('dart2js:noInline')
  static DisableTelemetryResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DisableTelemetryResponse>(
          DisableTelemetryResponse.$_createMessage);
  static DisableTelemetryResponse? _defaultInstance;

  @$pb.TagNumber(1)
  GetTelemetryStatusResponse get status => $_getN(0);
  @$pb.TagNumber(1)
  set status(GetTelemetryStatusResponse value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasStatus() => $_has(0);
  @$pb.TagNumber(1)
  void clearStatus() => $_clearField(1);
  @$pb.TagNumber(1)
  GetTelemetryStatusResponse ensureStatus() => $_ensure(0);

  /// Vrai si le point de collecte a reçu la demande d'effacement ; faux s'il
  /// était injoignable : l'identifiant s'y effacera après 90 jours sans
  /// message. La télémétrie est désactivée dans les deux cas.
  @$pb.TagNumber(2)
  $core.bool get forgotten => $_getBF(1);
  @$pb.TagNumber(2)
  set forgotten($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasForgotten() => $_has(1);
  @$pb.TagNumber(2)
  void clearForgotten() => $_clearField(2);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
