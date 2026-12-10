// This is a generated file - do not edit.
//
// Generated from forgenet/v1/servicelink.proto.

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

/// ServiceLink relie le service d'une application à une base installée depuis
/// le Marketplace : ses conteneurs entrent sur le réseau interne de la base, et
/// lui seul (ADR-0018). Le reste de l'application ne voit pas la base.
class ServiceLink extends $pb.GeneratedMessage {
  factory ServiceLink({
    $core.String? id,
    $core.String? databaseProjectId,
    $core.String? appProjectId,
    $core.String? appService,
    $core.Iterable<$core.String>? addresses,
    $core.String? createdBy,
    $1.Timestamp? createdAt,
  }) {
    final result = ServiceLink._();
    if (id != null) result.id = id;
    if (databaseProjectId != null) result.databaseProjectId = databaseProjectId;
    if (appProjectId != null) result.appProjectId = appProjectId;
    if (appService != null) result.appService = appService;
    if (addresses != null) result.addresses.addAll(addresses);
    if (createdBy != null) result.createdBy = createdBy;
    if (createdAt != null) result.createdAt = createdAt;
    return result;
  }

  ServiceLink._();

  factory ServiceLink.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ServiceLink()..mergeFromBuffer(data, registry);
  factory ServiceLink.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ServiceLink()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ServiceLink',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'forgenet.v1'),
      createEmptyInstance: ServiceLink.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'id')
    ..aOS(2, _omitFieldNames ? '' : 'databaseProjectId')
    ..aOS(3, _omitFieldNames ? '' : 'appProjectId')
    ..aOS(4, _omitFieldNames ? '' : 'appService')
    ..pPS(5, _omitFieldNames ? '' : 'addresses')
    ..aOS(6, _omitFieldNames ? '' : 'createdBy')
    ..aOM<$1.Timestamp>(7, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ServiceLink clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ServiceLink copyWith(void Function(ServiceLink) updates) =>
      super.copyWith((message) => updates(message as ServiceLink))
          as ServiceLink;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ServiceLink() / ServiceLink.new instead')
  static ServiceLink create() => ServiceLink._();
  static $pb.GeneratedMessage $_createMessage() => ServiceLink._();
  @$core.override
  ServiceLink createEmptyInstance() => ServiceLink._();
  @$core.pragma('dart2js:noInline')
  static ServiceLink getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ServiceLink>(
          ServiceLink.$_createMessage);
  static ServiceLink? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get id => $_getSZ(0);
  @$pb.TagNumber(1)
  set id($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasId() => $_has(0);
  @$pb.TagNumber(1)
  void clearId() => $_clearField(1);

  /// Projet de la base, ex: "pg".
  @$pb.TagNumber(2)
  $core.String get databaseProjectId => $_getSZ(1);
  @$pb.TagNumber(2)
  set databaseProjectId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDatabaseProjectId() => $_has(1);
  @$pb.TagNumber(2)
  void clearDatabaseProjectId() => $_clearField(2);

  /// Projet de l'application, ex: "boutique".
  @$pb.TagNumber(3)
  $core.String get appProjectId => $_getSZ(2);
  @$pb.TagNumber(3)
  set appProjectId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAppProjectId() => $_has(2);
  @$pb.TagNumber(3)
  void clearAppProjectId() => $_clearField(3);

  /// Service du fichier Compose de l'application, ex: "web".
  @$pb.TagNumber(4)
  $core.String get appService => $_getSZ(3);
  @$pb.TagNumber(4)
  set appService($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAppService() => $_has(3);
  @$pb.TagNumber(4)
  void clearAppService() => $_clearField(4);

  /// Où le service joint la base, ex: "postgres.pg.forgenet.internal:5432",
  /// d'après le dernier déploiement de la base. Vide si la base n'est plus
  /// joignable (son dernier déploiement ne déclare plus de port tcp).
  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get addresses => $_getList(4);

  /// Auteur de la liaison, ex: "user:usr_…".
  @$pb.TagNumber(6)
  $core.String get createdBy => $_getSZ(5);
  @$pb.TagNumber(6)
  set createdBy($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasCreatedBy() => $_has(5);
  @$pb.TagNumber(6)
  void clearCreatedBy() => $_clearField(6);

  @$pb.TagNumber(7)
  $1.Timestamp get createdAt => $_getN(6);
  @$pb.TagNumber(7)
  set createdAt($1.Timestamp value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasCreatedAt() => $_has(6);
  @$pb.TagNumber(7)
  void clearCreatedAt() => $_clearField(7);
  @$pb.TagNumber(7)
  $1.Timestamp ensureCreatedAt() => $_ensure(6);
}

class ListServiceLinksRequest extends $pb.GeneratedMessage {
  factory ListServiceLinksRequest({
    $core.String? projectId,
  }) {
    final result = ListServiceLinksRequest._();
    if (projectId != null) result.projectId = projectId;
    return result;
  }

  ListServiceLinksRequest._();

  factory ListServiceLinksRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListServiceLinksRequest()..mergeFromBuffer(data, registry);
  factory ListServiceLinksRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListServiceLinksRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListServiceLinksRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'forgenet.v1'),
      createEmptyInstance: ListServiceLinksRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'projectId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListServiceLinksRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListServiceLinksRequest copyWith(
          void Function(ListServiceLinksRequest) updates) =>
      super.copyWith((message) => updates(message as ListServiceLinksRequest))
          as ListServiceLinksRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListServiceLinksRequest() / ListServiceLinksRequest.new instead')
  static ListServiceLinksRequest create() => ListServiceLinksRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListServiceLinksRequest._();
  @$core.override
  ListServiceLinksRequest createEmptyInstance() => ListServiceLinksRequest._();
  @$core.pragma('dart2js:noInline')
  static ListServiceLinksRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListServiceLinksRequest>(
          ListServiceLinksRequest.$_createMessage);
  static ListServiceLinksRequest? _defaultInstance;

  /// Vide : toutes les liaisons. Sinon celles où ce projet est la base ou
  /// l'application.
  @$pb.TagNumber(1)
  $core.String get projectId => $_getSZ(0);
  @$pb.TagNumber(1)
  set projectId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasProjectId() => $_has(0);
  @$pb.TagNumber(1)
  void clearProjectId() => $_clearField(1);
}

class ListServiceLinksResponse extends $pb.GeneratedMessage {
  factory ListServiceLinksResponse({
    $core.Iterable<ServiceLink>? links,
  }) {
    final result = ListServiceLinksResponse._();
    if (links != null) result.links.addAll(links);
    return result;
  }

  ListServiceLinksResponse._();

  factory ListServiceLinksResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListServiceLinksResponse()..mergeFromBuffer(data, registry);
  factory ListServiceLinksResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListServiceLinksResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListServiceLinksResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'forgenet.v1'),
      createEmptyInstance: ListServiceLinksResponse.$_createMessage)
    ..pPM<ServiceLink>(1, _omitFieldNames ? '' : 'links',
        subBuilder: ServiceLink.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListServiceLinksResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListServiceLinksResponse copyWith(
          void Function(ListServiceLinksResponse) updates) =>
      super.copyWith((message) => updates(message as ListServiceLinksResponse))
          as ListServiceLinksResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListServiceLinksResponse() / ListServiceLinksResponse.new instead')
  static ListServiceLinksResponse create() => ListServiceLinksResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListServiceLinksResponse._();
  @$core.override
  ListServiceLinksResponse createEmptyInstance() =>
      ListServiceLinksResponse._();
  @$core.pragma('dart2js:noInline')
  static ListServiceLinksResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListServiceLinksResponse>(
          ListServiceLinksResponse.$_createMessage);
  static ListServiceLinksResponse? _defaultInstance;

  /// Triées par base, application puis service.
  @$pb.TagNumber(1)
  $pb.PbList<ServiceLink> get links => $_getList(0);
}

class AddServiceLinkRequest extends $pb.GeneratedMessage {
  factory AddServiceLinkRequest({
    $core.String? databaseProjectId,
    $core.String? appProjectId,
    $core.String? appService,
  }) {
    final result = AddServiceLinkRequest._();
    if (databaseProjectId != null) result.databaseProjectId = databaseProjectId;
    if (appProjectId != null) result.appProjectId = appProjectId;
    if (appService != null) result.appService = appService;
    return result;
  }

  AddServiceLinkRequest._();

  factory AddServiceLinkRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AddServiceLinkRequest()..mergeFromBuffer(data, registry);
  factory AddServiceLinkRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AddServiceLinkRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AddServiceLinkRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'forgenet.v1'),
      createEmptyInstance: AddServiceLinkRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'databaseProjectId')
    ..aOS(2, _omitFieldNames ? '' : 'appProjectId')
    ..aOS(3, _omitFieldNames ? '' : 'appService')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AddServiceLinkRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AddServiceLinkRequest copyWith(
          void Function(AddServiceLinkRequest) updates) =>
      super.copyWith((message) => updates(message as AddServiceLinkRequest))
          as AddServiceLinkRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AddServiceLinkRequest() / AddServiceLinkRequest.new instead')
  static AddServiceLinkRequest create() => AddServiceLinkRequest._();
  static $pb.GeneratedMessage $_createMessage() => AddServiceLinkRequest._();
  @$core.override
  AddServiceLinkRequest createEmptyInstance() => AddServiceLinkRequest._();
  @$core.pragma('dart2js:noInline')
  static AddServiceLinkRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AddServiceLinkRequest>(
          AddServiceLinkRequest.$_createMessage);
  static AddServiceLinkRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get databaseProjectId => $_getSZ(0);
  @$pb.TagNumber(1)
  set databaseProjectId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDatabaseProjectId() => $_has(0);
  @$pb.TagNumber(1)
  void clearDatabaseProjectId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get appProjectId => $_getSZ(1);
  @$pb.TagNumber(2)
  set appProjectId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAppProjectId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAppProjectId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get appService => $_getSZ(2);
  @$pb.TagNumber(3)
  set appService($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAppService() => $_has(2);
  @$pb.TagNumber(3)
  void clearAppService() => $_clearField(3);
}

class AddServiceLinkResponse extends $pb.GeneratedMessage {
  factory AddServiceLinkResponse({
    ServiceLink? link,
  }) {
    final result = AddServiceLinkResponse._();
    if (link != null) result.link = link;
    return result;
  }

  AddServiceLinkResponse._();

  factory AddServiceLinkResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AddServiceLinkResponse()..mergeFromBuffer(data, registry);
  factory AddServiceLinkResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AddServiceLinkResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AddServiceLinkResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'forgenet.v1'),
      createEmptyInstance: AddServiceLinkResponse.$_createMessage)
    ..aOM<ServiceLink>(1, _omitFieldNames ? '' : 'link',
        subBuilder: ServiceLink.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AddServiceLinkResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AddServiceLinkResponse copyWith(
          void Function(AddServiceLinkResponse) updates) =>
      super.copyWith((message) => updates(message as AddServiceLinkResponse))
          as AddServiceLinkResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AddServiceLinkResponse() / AddServiceLinkResponse.new instead')
  static AddServiceLinkResponse create() => AddServiceLinkResponse._();
  static $pb.GeneratedMessage $_createMessage() => AddServiceLinkResponse._();
  @$core.override
  AddServiceLinkResponse createEmptyInstance() => AddServiceLinkResponse._();
  @$core.pragma('dart2js:noInline')
  static AddServiceLinkResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AddServiceLinkResponse>(
          AddServiceLinkResponse.$_createMessage);
  static AddServiceLinkResponse? _defaultInstance;

  @$pb.TagNumber(1)
  ServiceLink get link => $_getN(0);
  @$pb.TagNumber(1)
  set link(ServiceLink value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasLink() => $_has(0);
  @$pb.TagNumber(1)
  void clearLink() => $_clearField(1);
  @$pb.TagNumber(1)
  ServiceLink ensureLink() => $_ensure(0);
}

class RemoveServiceLinkRequest extends $pb.GeneratedMessage {
  factory RemoveServiceLinkRequest({
    $core.String? linkId,
  }) {
    final result = RemoveServiceLinkRequest._();
    if (linkId != null) result.linkId = linkId;
    return result;
  }

  RemoveServiceLinkRequest._();

  factory RemoveServiceLinkRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoveServiceLinkRequest()..mergeFromBuffer(data, registry);
  factory RemoveServiceLinkRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoveServiceLinkRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoveServiceLinkRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'forgenet.v1'),
      createEmptyInstance: RemoveServiceLinkRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'linkId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveServiceLinkRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveServiceLinkRequest copyWith(
          void Function(RemoveServiceLinkRequest) updates) =>
      super.copyWith((message) => updates(message as RemoveServiceLinkRequest))
          as RemoveServiceLinkRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RemoveServiceLinkRequest() / RemoveServiceLinkRequest.new instead')
  static RemoveServiceLinkRequest create() => RemoveServiceLinkRequest._();
  static $pb.GeneratedMessage $_createMessage() => RemoveServiceLinkRequest._();
  @$core.override
  RemoveServiceLinkRequest createEmptyInstance() =>
      RemoveServiceLinkRequest._();
  @$core.pragma('dart2js:noInline')
  static RemoveServiceLinkRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoveServiceLinkRequest>(
          RemoveServiceLinkRequest.$_createMessage);
  static RemoveServiceLinkRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get linkId => $_getSZ(0);
  @$pb.TagNumber(1)
  set linkId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasLinkId() => $_has(0);
  @$pb.TagNumber(1)
  void clearLinkId() => $_clearField(1);
}

class RemoveServiceLinkResponse extends $pb.GeneratedMessage {
  factory RemoveServiceLinkResponse() => RemoveServiceLinkResponse._();

  RemoveServiceLinkResponse._();

  factory RemoveServiceLinkResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoveServiceLinkResponse()..mergeFromBuffer(data, registry);
  factory RemoveServiceLinkResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoveServiceLinkResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoveServiceLinkResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'forgenet.v1'),
      createEmptyInstance: RemoveServiceLinkResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveServiceLinkResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveServiceLinkResponse copyWith(
          void Function(RemoveServiceLinkResponse) updates) =>
      super.copyWith((message) => updates(message as RemoveServiceLinkResponse))
          as RemoveServiceLinkResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RemoveServiceLinkResponse() / RemoveServiceLinkResponse.new instead')
  static RemoveServiceLinkResponse create() => RemoveServiceLinkResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RemoveServiceLinkResponse._();
  @$core.override
  RemoveServiceLinkResponse createEmptyInstance() =>
      RemoveServiceLinkResponse._();
  @$core.pragma('dart2js:noInline')
  static RemoveServiceLinkResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoveServiceLinkResponse>(
          RemoveServiceLinkResponse.$_createMessage);
  static RemoveServiceLinkResponse? _defaultInstance;
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
