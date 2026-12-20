part of '../commands.dart';

@freezed
abstract class CommandDefinition with _$CommandDefinition {
  const CommandDefinition._();

  const factory CommandDefinition({
    /// [name] is the name of the command, this is also the translation key.
    required String name,

    /// [description] is the fallback name of the command, when the translation is not available.
    String? description,

    /// [source] is the source of the command.
    @CommandDefinitionSourceConverter() required List<CommandDefinitionSource> sources,

    /// [payload] is the list of parameters of the command.
    required List<CommandPayloadDefinition> payload,
  }) = _CommandDefinition;

  factory CommandDefinition.fromJson(Map<String, dynamic> json) => _$CommandDefinitionFromJson(json);

  /// [toInput] converts this output definition into a mutable [CommandDefinitionInput].
  ///
  /// A null [description] becomes an empty string.
  CommandDefinitionInput toInput() => CommandDefinitionInput(
    name: name,
    description: description ?? '',
    sources: [...sources],
    payload: payload.map((e) => e.toInput()).toList(),
  );

  // coverage:ignore-start
  /// [fragment] is the fragment of the command definition.
  static GqlFragment get fragment => GqlFragment(
    name: 'CommandDefinitionFragment',
    onType: 'CommandDefinition',
    fields: [
      GqlField(name: 'name'),
      GqlField(name: 'description'),
      GqlField(name: 'sources'),
      GqlField(name: 'payload', fragment: CommandPayloadDefinition.fragment),
    ],
  );
  // coverage:ignore-end
}
