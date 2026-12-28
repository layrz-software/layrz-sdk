// GENERATED CODE - DO NOT MODIFY BY HAND
// coverage:ignore-file
// ignore_for_file: type=lint
// ignore_for_file: unused_element, deprecated_member_use, deprecated_member_use_from_same_package, use_function_type_syntax_for_parameters, unnecessary_const, avoid_init_to_null, invalid_override_different_default_values_named, prefer_expression_function_bodies, annotate_overrides, invalid_annotation_target, unnecessary_question_mark

part of 'tenvio.dart';

// **************************************************************************
// FreezedGenerator
// **************************************************************************

// dart format off
T _$identity<T>(T value) => value;

/// @nodoc
mixin _$TenvioCustomProperty {

/// [name] is the name of the property.
 String get name;/// [dataType] is the data type of the property.
@JsonKey(unknownEnumValue: TenvioPropertyDataType.string) TenvioPropertyDataType get dataType;/// [isRequired] is a flag that indicates if the property is required.
 bool get isRequired;/// [choices] is the list of choices for the property.
/// Only available when the data type is [TenvioPropertyDataType.choice] or
/// [TenvioPropertyDataType.multipleChoices].
 List<String> get choices;/// [minValue] is the minimum value for the property. Only available when the data type is
/// [TenvioPropertyDataType.number].
 double? get minValue;/// [maxValue] is the maximum value for the property. Only available when the data type is
/// [TenvioPropertyDataType.number].
 double? get maxValue;/// [minLength] is the minimum length for the property. Only available when the data type is
/// [TenvioPropertyDataType.string].
 int? get minLength;/// [maxLength] is the maximum length for the property. Only available when the data type is
/// [TenvioPropertyDataType.string].
 int? get maxLength;/// [maxFileSize] is the maximum file size for the property. Only available when the data type is
/// [TenvioPropertyDataType.file].
 int? get maxFileSize;/// [defaultValue] is the default value for the property. Can be a string, a number or a JSON structure.
@TenvioDynamicValueConverter() Object? get defaultValue;
/// Create a copy of TenvioCustomProperty
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioCustomPropertyCopyWith<TenvioCustomProperty> get copyWith => _$TenvioCustomPropertyCopyWithImpl<TenvioCustomProperty>(this as TenvioCustomProperty, _$identity);

  /// Serializes this TenvioCustomProperty to a JSON map.
  Map<String, dynamic> toJson();


@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is TenvioCustomProperty&&(identical(other.name, name) || other.name == name)&&(identical(other.dataType, dataType) || other.dataType == dataType)&&(identical(other.isRequired, isRequired) || other.isRequired == isRequired)&&const DeepCollectionEquality().equals(other.choices, choices)&&(identical(other.minValue, minValue) || other.minValue == minValue)&&(identical(other.maxValue, maxValue) || other.maxValue == maxValue)&&(identical(other.minLength, minLength) || other.minLength == minLength)&&(identical(other.maxLength, maxLength) || other.maxLength == maxLength)&&(identical(other.maxFileSize, maxFileSize) || other.maxFileSize == maxFileSize)&&const DeepCollectionEquality().equals(other.defaultValue, defaultValue));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,name,dataType,isRequired,const DeepCollectionEquality().hash(choices),minValue,maxValue,minLength,maxLength,maxFileSize,const DeepCollectionEquality().hash(defaultValue));

@override
String toString() {
  return 'TenvioCustomProperty(name: $name, dataType: $dataType, isRequired: $isRequired, choices: $choices, minValue: $minValue, maxValue: $maxValue, minLength: $minLength, maxLength: $maxLength, maxFileSize: $maxFileSize, defaultValue: $defaultValue)';
}


}

/// @nodoc
abstract mixin class $TenvioCustomPropertyCopyWith<$Res>  {
  factory $TenvioCustomPropertyCopyWith(TenvioCustomProperty value, $Res Function(TenvioCustomProperty) _then) = _$TenvioCustomPropertyCopyWithImpl;
@useResult
$Res call({
 String name,@JsonKey(unknownEnumValue: TenvioPropertyDataType.string) TenvioPropertyDataType dataType, bool isRequired, List<String> choices, double? minValue, double? maxValue, int? minLength, int? maxLength, int? maxFileSize,@TenvioDynamicValueConverter() Object? defaultValue
});




}
/// @nodoc
class _$TenvioCustomPropertyCopyWithImpl<$Res>
    implements $TenvioCustomPropertyCopyWith<$Res> {
  _$TenvioCustomPropertyCopyWithImpl(this._self, this._then);

  final TenvioCustomProperty _self;
  final $Res Function(TenvioCustomProperty) _then;

/// Create a copy of TenvioCustomProperty
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? name = null,Object? dataType = null,Object? isRequired = null,Object? choices = null,Object? minValue = freezed,Object? maxValue = freezed,Object? minLength = freezed,Object? maxLength = freezed,Object? maxFileSize = freezed,Object? defaultValue = freezed,}) {
  return _then(_self.copyWith(
name: null == name ? _self.name : name // ignore: cast_nullable_to_non_nullable
as String,dataType: null == dataType ? _self.dataType : dataType // ignore: cast_nullable_to_non_nullable
as TenvioPropertyDataType,isRequired: null == isRequired ? _self.isRequired : isRequired // ignore: cast_nullable_to_non_nullable
as bool,choices: null == choices ? _self.choices : choices // ignore: cast_nullable_to_non_nullable
as List<String>,minValue: freezed == minValue ? _self.minValue : minValue // ignore: cast_nullable_to_non_nullable
as double?,maxValue: freezed == maxValue ? _self.maxValue : maxValue // ignore: cast_nullable_to_non_nullable
as double?,minLength: freezed == minLength ? _self.minLength : minLength // ignore: cast_nullable_to_non_nullable
as int?,maxLength: freezed == maxLength ? _self.maxLength : maxLength // ignore: cast_nullable_to_non_nullable
as int?,maxFileSize: freezed == maxFileSize ? _self.maxFileSize : maxFileSize // ignore: cast_nullable_to_non_nullable
as int?,defaultValue: freezed == defaultValue ? _self.defaultValue : defaultValue ,
  ));
}

}


/// Adds pattern-matching-related methods to [TenvioCustomProperty].
extension TenvioCustomPropertyPatterns on TenvioCustomProperty {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioCustomProperty value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioCustomProperty() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioCustomProperty value)  $default,){
final _that = this;
switch (_that) {
case _TenvioCustomProperty():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioCustomProperty value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioCustomProperty() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String name, @JsonKey(unknownEnumValue: TenvioPropertyDataType.string)  TenvioPropertyDataType dataType,  bool isRequired,  List<String> choices,  double? minValue,  double? maxValue,  int? minLength,  int? maxLength,  int? maxFileSize, @TenvioDynamicValueConverter()  Object? defaultValue)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioCustomProperty() when $default != null:
return $default(_that.name,_that.dataType,_that.isRequired,_that.choices,_that.minValue,_that.maxValue,_that.minLength,_that.maxLength,_that.maxFileSize,_that.defaultValue);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String name, @JsonKey(unknownEnumValue: TenvioPropertyDataType.string)  TenvioPropertyDataType dataType,  bool isRequired,  List<String> choices,  double? minValue,  double? maxValue,  int? minLength,  int? maxLength,  int? maxFileSize, @TenvioDynamicValueConverter()  Object? defaultValue)  $default,) {final _that = this;
switch (_that) {
case _TenvioCustomProperty():
return $default(_that.name,_that.dataType,_that.isRequired,_that.choices,_that.minValue,_that.maxValue,_that.minLength,_that.maxLength,_that.maxFileSize,_that.defaultValue);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String name, @JsonKey(unknownEnumValue: TenvioPropertyDataType.string)  TenvioPropertyDataType dataType,  bool isRequired,  List<String> choices,  double? minValue,  double? maxValue,  int? minLength,  int? maxLength,  int? maxFileSize, @TenvioDynamicValueConverter()  Object? defaultValue)?  $default,) {final _that = this;
switch (_that) {
case _TenvioCustomProperty() when $default != null:
return $default(_that.name,_that.dataType,_that.isRequired,_that.choices,_that.minValue,_that.maxValue,_that.minLength,_that.maxLength,_that.maxFileSize,_that.defaultValue);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioCustomProperty extends TenvioCustomProperty {
  const _TenvioCustomProperty({required this.name, @JsonKey(unknownEnumValue: TenvioPropertyDataType.string) required this.dataType, this.isRequired = false, this.choices = const [], this.minValue, this.maxValue, this.minLength, this.maxLength, this.maxFileSize, @TenvioDynamicValueConverter() this.defaultValue}): super._();
  factory _TenvioCustomProperty.fromJson(Map<String, dynamic> json) => _$TenvioCustomPropertyFromJson(json);

/// [name] is the name of the property.
@override final  String name;
/// [dataType] is the data type of the property.
@override@JsonKey(unknownEnumValue: TenvioPropertyDataType.string) final  TenvioPropertyDataType dataType;
/// [isRequired] is a flag that indicates if the property is required.
@override@JsonKey() final  bool isRequired;
/// [choices] is the list of choices for the property.
/// Only available when the data type is [TenvioPropertyDataType.choice] or
/// [TenvioPropertyDataType.multipleChoices].
@override@JsonKey() final  List<String> choices;
/// [minValue] is the minimum value for the property. Only available when the data type is
/// [TenvioPropertyDataType.number].
@override final  double? minValue;
/// [maxValue] is the maximum value for the property. Only available when the data type is
/// [TenvioPropertyDataType.number].
@override final  double? maxValue;
/// [minLength] is the minimum length for the property. Only available when the data type is
/// [TenvioPropertyDataType.string].
@override final  int? minLength;
/// [maxLength] is the maximum length for the property. Only available when the data type is
/// [TenvioPropertyDataType.string].
@override final  int? maxLength;
/// [maxFileSize] is the maximum file size for the property. Only available when the data type is
/// [TenvioPropertyDataType.file].
@override final  int? maxFileSize;
/// [defaultValue] is the default value for the property. Can be a string, a number or a JSON structure.
@override@TenvioDynamicValueConverter() final  Object? defaultValue;

/// Create a copy of TenvioCustomProperty
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioCustomPropertyCopyWith<_TenvioCustomProperty> get copyWith => __$TenvioCustomPropertyCopyWithImpl<_TenvioCustomProperty>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioCustomPropertyToJson(this, );
}

@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is _TenvioCustomProperty&&(identical(other.name, name) || other.name == name)&&(identical(other.dataType, dataType) || other.dataType == dataType)&&(identical(other.isRequired, isRequired) || other.isRequired == isRequired)&&const DeepCollectionEquality().equals(other.choices, choices)&&(identical(other.minValue, minValue) || other.minValue == minValue)&&(identical(other.maxValue, maxValue) || other.maxValue == maxValue)&&(identical(other.minLength, minLength) || other.minLength == minLength)&&(identical(other.maxLength, maxLength) || other.maxLength == maxLength)&&(identical(other.maxFileSize, maxFileSize) || other.maxFileSize == maxFileSize)&&const DeepCollectionEquality().equals(other.defaultValue, defaultValue));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,name,dataType,isRequired,const DeepCollectionEquality().hash(choices),minValue,maxValue,minLength,maxLength,maxFileSize,const DeepCollectionEquality().hash(defaultValue));

@override
String toString() {
  return 'TenvioCustomProperty(name: $name, dataType: $dataType, isRequired: $isRequired, choices: $choices, minValue: $minValue, maxValue: $maxValue, minLength: $minLength, maxLength: $maxLength, maxFileSize: $maxFileSize, defaultValue: $defaultValue)';
}


}

/// @nodoc
abstract mixin class _$TenvioCustomPropertyCopyWith<$Res> implements $TenvioCustomPropertyCopyWith<$Res> {
  factory _$TenvioCustomPropertyCopyWith(_TenvioCustomProperty value, $Res Function(_TenvioCustomProperty) _then) = __$TenvioCustomPropertyCopyWithImpl;
@override @useResult
$Res call({
 String name,@JsonKey(unknownEnumValue: TenvioPropertyDataType.string) TenvioPropertyDataType dataType, bool isRequired, List<String> choices, double? minValue, double? maxValue, int? minLength, int? maxLength, int? maxFileSize,@TenvioDynamicValueConverter() Object? defaultValue
});




}
/// @nodoc
class __$TenvioCustomPropertyCopyWithImpl<$Res>
    implements _$TenvioCustomPropertyCopyWith<$Res> {
  __$TenvioCustomPropertyCopyWithImpl(this._self, this._then);

  final _TenvioCustomProperty _self;
  final $Res Function(_TenvioCustomProperty) _then;

/// Create a copy of TenvioCustomProperty
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? name = null,Object? dataType = null,Object? isRequired = null,Object? choices = null,Object? minValue = freezed,Object? maxValue = freezed,Object? minLength = freezed,Object? maxLength = freezed,Object? maxFileSize = freezed,Object? defaultValue = freezed,}) {
  return _then(_TenvioCustomProperty(
name: null == name ? _self.name : name // ignore: cast_nullable_to_non_nullable
as String,dataType: null == dataType ? _self.dataType : dataType // ignore: cast_nullable_to_non_nullable
as TenvioPropertyDataType,isRequired: null == isRequired ? _self.isRequired : isRequired // ignore: cast_nullable_to_non_nullable
as bool,choices: null == choices ? _self.choices : choices // ignore: cast_nullable_to_non_nullable
as List<String>,minValue: freezed == minValue ? _self.minValue : minValue // ignore: cast_nullable_to_non_nullable
as double?,maxValue: freezed == maxValue ? _self.maxValue : maxValue // ignore: cast_nullable_to_non_nullable
as double?,minLength: freezed == minLength ? _self.minLength : minLength // ignore: cast_nullable_to_non_nullable
as int?,maxLength: freezed == maxLength ? _self.maxLength : maxLength // ignore: cast_nullable_to_non_nullable
as int?,maxFileSize: freezed == maxFileSize ? _self.maxFileSize : maxFileSize // ignore: cast_nullable_to_non_nullable
as int?,defaultValue: freezed == defaultValue ? _self.defaultValue : defaultValue ,
  ));
}


}


/// @nodoc
mixin _$TenvioCustomPropertyInput {

/// [name] is the name of the property. Defaults to an empty string.
 String get name;/// [name] is the name of the property. Defaults to an empty string.
 set name(String value);/// [dataType] is the data type of the property. Defaults to [TenvioPropertyDataType.string].
@JsonKey(unknownEnumValue: TenvioPropertyDataType.string) TenvioPropertyDataType get dataType;/// [dataType] is the data type of the property. Defaults to [TenvioPropertyDataType.string].
@JsonKey(unknownEnumValue: TenvioPropertyDataType.string) set dataType(TenvioPropertyDataType value);/// [isRequired] is a flag that indicates if the property is required. Defaults to `false`.
 bool get isRequired;/// [isRequired] is a flag that indicates if the property is required. Defaults to `false`.
 set isRequired(bool value);/// [choices] is the list of choices for the property. Defaults to an empty list.
 List<String> get choices;/// [choices] is the list of choices for the property. Defaults to an empty list.
 set choices(List<String> value);/// [minValue] is the minimum value for the property.
 double? get minValue;/// [minValue] is the minimum value for the property.
 set minValue(double? value);/// [maxValue] is the maximum value for the property.
 double? get maxValue;/// [maxValue] is the maximum value for the property.
 set maxValue(double? value);/// [minLength] is the minimum length for the property.
 int? get minLength;/// [minLength] is the minimum length for the property.
 set minLength(int? value);/// [maxLength] is the maximum length for the property.
 int? get maxLength;/// [maxLength] is the maximum length for the property.
 set maxLength(int? value);/// [maxFileSize] is the maximum file size for the property.
 int? get maxFileSize;/// [maxFileSize] is the maximum file size for the property.
 set maxFileSize(int? value);/// [defaultValue] is the default value for the property. Can be a string, a number or a JSON structure.
@TenvioDynamicValueConverter() Object? get defaultValue;/// [defaultValue] is the default value for the property. Can be a string, a number or a JSON structure.
@TenvioDynamicValueConverter() set defaultValue(Object? value);
/// Create a copy of TenvioCustomPropertyInput
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioCustomPropertyInputCopyWith<TenvioCustomPropertyInput> get copyWith => _$TenvioCustomPropertyInputCopyWithImpl<TenvioCustomPropertyInput>(this as TenvioCustomPropertyInput, _$identity);

  /// Serializes this TenvioCustomPropertyInput to a JSON map.
  Map<String, dynamic> toJson();




@override
String toString() {
  return 'TenvioCustomPropertyInput(name: $name, dataType: $dataType, isRequired: $isRequired, choices: $choices, minValue: $minValue, maxValue: $maxValue, minLength: $minLength, maxLength: $maxLength, maxFileSize: $maxFileSize, defaultValue: $defaultValue)';
}


}

/// @nodoc
abstract mixin class $TenvioCustomPropertyInputCopyWith<$Res>  {
  factory $TenvioCustomPropertyInputCopyWith(TenvioCustomPropertyInput value, $Res Function(TenvioCustomPropertyInput) _then) = _$TenvioCustomPropertyInputCopyWithImpl;
@useResult
$Res call({
 String name,@JsonKey(unknownEnumValue: TenvioPropertyDataType.string) TenvioPropertyDataType dataType, bool isRequired, List<String> choices, double? minValue, double? maxValue, int? minLength, int? maxLength, int? maxFileSize,@TenvioDynamicValueConverter() Object? defaultValue
});




}
/// @nodoc
class _$TenvioCustomPropertyInputCopyWithImpl<$Res>
    implements $TenvioCustomPropertyInputCopyWith<$Res> {
  _$TenvioCustomPropertyInputCopyWithImpl(this._self, this._then);

  final TenvioCustomPropertyInput _self;
  final $Res Function(TenvioCustomPropertyInput) _then;

/// Create a copy of TenvioCustomPropertyInput
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? name = null,Object? dataType = null,Object? isRequired = null,Object? choices = null,Object? minValue = freezed,Object? maxValue = freezed,Object? minLength = freezed,Object? maxLength = freezed,Object? maxFileSize = freezed,Object? defaultValue = freezed,}) {
  return _then(_self.copyWith(
name: null == name ? _self.name : name // ignore: cast_nullable_to_non_nullable
as String,dataType: null == dataType ? _self.dataType : dataType // ignore: cast_nullable_to_non_nullable
as TenvioPropertyDataType,isRequired: null == isRequired ? _self.isRequired : isRequired // ignore: cast_nullable_to_non_nullable
as bool,choices: null == choices ? _self.choices : choices // ignore: cast_nullable_to_non_nullable
as List<String>,minValue: freezed == minValue ? _self.minValue : minValue // ignore: cast_nullable_to_non_nullable
as double?,maxValue: freezed == maxValue ? _self.maxValue : maxValue // ignore: cast_nullable_to_non_nullable
as double?,minLength: freezed == minLength ? _self.minLength : minLength // ignore: cast_nullable_to_non_nullable
as int?,maxLength: freezed == maxLength ? _self.maxLength : maxLength // ignore: cast_nullable_to_non_nullable
as int?,maxFileSize: freezed == maxFileSize ? _self.maxFileSize : maxFileSize // ignore: cast_nullable_to_non_nullable
as int?,defaultValue: freezed == defaultValue ? _self.defaultValue : defaultValue ,
  ));
}

}


/// Adds pattern-matching-related methods to [TenvioCustomPropertyInput].
extension TenvioCustomPropertyInputPatterns on TenvioCustomPropertyInput {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioCustomPropertyInput value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioCustomPropertyInput() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioCustomPropertyInput value)  $default,){
final _that = this;
switch (_that) {
case _TenvioCustomPropertyInput():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioCustomPropertyInput value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioCustomPropertyInput() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String name, @JsonKey(unknownEnumValue: TenvioPropertyDataType.string)  TenvioPropertyDataType dataType,  bool isRequired,  List<String> choices,  double? minValue,  double? maxValue,  int? minLength,  int? maxLength,  int? maxFileSize, @TenvioDynamicValueConverter()  Object? defaultValue)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioCustomPropertyInput() when $default != null:
return $default(_that.name,_that.dataType,_that.isRequired,_that.choices,_that.minValue,_that.maxValue,_that.minLength,_that.maxLength,_that.maxFileSize,_that.defaultValue);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String name, @JsonKey(unknownEnumValue: TenvioPropertyDataType.string)  TenvioPropertyDataType dataType,  bool isRequired,  List<String> choices,  double? minValue,  double? maxValue,  int? minLength,  int? maxLength,  int? maxFileSize, @TenvioDynamicValueConverter()  Object? defaultValue)  $default,) {final _that = this;
switch (_that) {
case _TenvioCustomPropertyInput():
return $default(_that.name,_that.dataType,_that.isRequired,_that.choices,_that.minValue,_that.maxValue,_that.minLength,_that.maxLength,_that.maxFileSize,_that.defaultValue);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String name, @JsonKey(unknownEnumValue: TenvioPropertyDataType.string)  TenvioPropertyDataType dataType,  bool isRequired,  List<String> choices,  double? minValue,  double? maxValue,  int? minLength,  int? maxLength,  int? maxFileSize, @TenvioDynamicValueConverter()  Object? defaultValue)?  $default,) {final _that = this;
switch (_that) {
case _TenvioCustomPropertyInput() when $default != null:
return $default(_that.name,_that.dataType,_that.isRequired,_that.choices,_that.minValue,_that.maxValue,_that.minLength,_that.maxLength,_that.maxFileSize,_that.defaultValue);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioCustomPropertyInput extends TenvioCustomPropertyInput {
   _TenvioCustomPropertyInput({this.name = '', @JsonKey(unknownEnumValue: TenvioPropertyDataType.string) this.dataType = TenvioPropertyDataType.string, this.isRequired = false, this.choices = const [], this.minValue, this.maxValue, this.minLength, this.maxLength, this.maxFileSize, @TenvioDynamicValueConverter() this.defaultValue}): super._();
  factory _TenvioCustomPropertyInput.fromJson(Map<String, dynamic> json) => _$TenvioCustomPropertyInputFromJson(json);

/// [name] is the name of the property. Defaults to an empty string.
@override@JsonKey()  String name;
/// [dataType] is the data type of the property. Defaults to [TenvioPropertyDataType.string].
@override@JsonKey(unknownEnumValue: TenvioPropertyDataType.string)  TenvioPropertyDataType dataType;
/// [isRequired] is a flag that indicates if the property is required. Defaults to `false`.
@override@JsonKey()  bool isRequired;
/// [choices] is the list of choices for the property. Defaults to an empty list.
@override@JsonKey()  List<String> choices;
/// [minValue] is the minimum value for the property.
@override  double? minValue;
/// [maxValue] is the maximum value for the property.
@override  double? maxValue;
/// [minLength] is the minimum length for the property.
@override  int? minLength;
/// [maxLength] is the maximum length for the property.
@override  int? maxLength;
/// [maxFileSize] is the maximum file size for the property.
@override  int? maxFileSize;
/// [defaultValue] is the default value for the property. Can be a string, a number or a JSON structure.
@override@TenvioDynamicValueConverter()  Object? defaultValue;

/// Create a copy of TenvioCustomPropertyInput
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioCustomPropertyInputCopyWith<_TenvioCustomPropertyInput> get copyWith => __$TenvioCustomPropertyInputCopyWithImpl<_TenvioCustomPropertyInput>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioCustomPropertyInputToJson(this, );
}



@override
String toString() {
  return 'TenvioCustomPropertyInput(name: $name, dataType: $dataType, isRequired: $isRequired, choices: $choices, minValue: $minValue, maxValue: $maxValue, minLength: $minLength, maxLength: $maxLength, maxFileSize: $maxFileSize, defaultValue: $defaultValue)';
}


}

/// @nodoc
abstract mixin class _$TenvioCustomPropertyInputCopyWith<$Res> implements $TenvioCustomPropertyInputCopyWith<$Res> {
  factory _$TenvioCustomPropertyInputCopyWith(_TenvioCustomPropertyInput value, $Res Function(_TenvioCustomPropertyInput) _then) = __$TenvioCustomPropertyInputCopyWithImpl;
@override @useResult
$Res call({
 String name,@JsonKey(unknownEnumValue: TenvioPropertyDataType.string) TenvioPropertyDataType dataType, bool isRequired, List<String> choices, double? minValue, double? maxValue, int? minLength, int? maxLength, int? maxFileSize,@TenvioDynamicValueConverter() Object? defaultValue
});




}
/// @nodoc
class __$TenvioCustomPropertyInputCopyWithImpl<$Res>
    implements _$TenvioCustomPropertyInputCopyWith<$Res> {
  __$TenvioCustomPropertyInputCopyWithImpl(this._self, this._then);

  final _TenvioCustomPropertyInput _self;
  final $Res Function(_TenvioCustomPropertyInput) _then;

/// Create a copy of TenvioCustomPropertyInput
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? name = null,Object? dataType = null,Object? isRequired = null,Object? choices = null,Object? minValue = freezed,Object? maxValue = freezed,Object? minLength = freezed,Object? maxLength = freezed,Object? maxFileSize = freezed,Object? defaultValue = freezed,}) {
  return _then(_TenvioCustomPropertyInput(
name: null == name ? _self.name : name // ignore: cast_nullable_to_non_nullable
as String,dataType: null == dataType ? _self.dataType : dataType // ignore: cast_nullable_to_non_nullable
as TenvioPropertyDataType,isRequired: null == isRequired ? _self.isRequired : isRequired // ignore: cast_nullable_to_non_nullable
as bool,choices: null == choices ? _self.choices : choices // ignore: cast_nullable_to_non_nullable
as List<String>,minValue: freezed == minValue ? _self.minValue : minValue // ignore: cast_nullable_to_non_nullable
as double?,maxValue: freezed == maxValue ? _self.maxValue : maxValue // ignore: cast_nullable_to_non_nullable
as double?,minLength: freezed == minLength ? _self.minLength : minLength // ignore: cast_nullable_to_non_nullable
as int?,maxLength: freezed == maxLength ? _self.maxLength : maxLength // ignore: cast_nullable_to_non_nullable
as int?,maxFileSize: freezed == maxFileSize ? _self.maxFileSize : maxFileSize // ignore: cast_nullable_to_non_nullable
as int?,defaultValue: freezed == defaultValue ? _self.defaultValue : defaultValue ,
  ));
}


}


/// @nodoc
mixin _$TenvioDestinationSetup {

/// [address] is the address of the destination. Defaults to an empty string.
 String get address;/// [address] is the address of the destination. Defaults to an empty string.
 set address(String value);/// [latitude] is the latitude of the destination.
 double? get latitude;/// [latitude] is the latitude of the destination.
 set latitude(double? value);/// [longitude] is the longitude of the destination.
 double? get longitude;/// [longitude] is the longitude of the destination.
 set longitude(double? value);/// [addressIsPlusCode] indicates if the [address] is a plus code. Defaults to `false`.
 bool get addressIsPlusCode;/// [addressIsPlusCode] indicates if the [address] is a plus code. Defaults to `false`.
 set addressIsPlusCode(bool value);
/// Create a copy of TenvioDestinationSetup
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioDestinationSetupCopyWith<TenvioDestinationSetup> get copyWith => _$TenvioDestinationSetupCopyWithImpl<TenvioDestinationSetup>(this as TenvioDestinationSetup, _$identity);

  /// Serializes this TenvioDestinationSetup to a JSON map.
  Map<String, dynamic> toJson();




@override
String toString() {
  return 'TenvioDestinationSetup(address: $address, latitude: $latitude, longitude: $longitude, addressIsPlusCode: $addressIsPlusCode)';
}


}

/// @nodoc
abstract mixin class $TenvioDestinationSetupCopyWith<$Res>  {
  factory $TenvioDestinationSetupCopyWith(TenvioDestinationSetup value, $Res Function(TenvioDestinationSetup) _then) = _$TenvioDestinationSetupCopyWithImpl;
@useResult
$Res call({
 String address, double? latitude, double? longitude, bool addressIsPlusCode
});




}
/// @nodoc
class _$TenvioDestinationSetupCopyWithImpl<$Res>
    implements $TenvioDestinationSetupCopyWith<$Res> {
  _$TenvioDestinationSetupCopyWithImpl(this._self, this._then);

  final TenvioDestinationSetup _self;
  final $Res Function(TenvioDestinationSetup) _then;

/// Create a copy of TenvioDestinationSetup
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? address = null,Object? latitude = freezed,Object? longitude = freezed,Object? addressIsPlusCode = null,}) {
  return _then(_self.copyWith(
address: null == address ? _self.address : address // ignore: cast_nullable_to_non_nullable
as String,latitude: freezed == latitude ? _self.latitude : latitude // ignore: cast_nullable_to_non_nullable
as double?,longitude: freezed == longitude ? _self.longitude : longitude // ignore: cast_nullable_to_non_nullable
as double?,addressIsPlusCode: null == addressIsPlusCode ? _self.addressIsPlusCode : addressIsPlusCode // ignore: cast_nullable_to_non_nullable
as bool,
  ));
}

}


/// Adds pattern-matching-related methods to [TenvioDestinationSetup].
extension TenvioDestinationSetupPatterns on TenvioDestinationSetup {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioDestinationSetup value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioDestinationSetup() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioDestinationSetup value)  $default,){
final _that = this;
switch (_that) {
case _TenvioDestinationSetup():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioDestinationSetup value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioDestinationSetup() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String address,  double? latitude,  double? longitude,  bool addressIsPlusCode)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioDestinationSetup() when $default != null:
return $default(_that.address,_that.latitude,_that.longitude,_that.addressIsPlusCode);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String address,  double? latitude,  double? longitude,  bool addressIsPlusCode)  $default,) {final _that = this;
switch (_that) {
case _TenvioDestinationSetup():
return $default(_that.address,_that.latitude,_that.longitude,_that.addressIsPlusCode);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String address,  double? latitude,  double? longitude,  bool addressIsPlusCode)?  $default,) {final _that = this;
switch (_that) {
case _TenvioDestinationSetup() when $default != null:
return $default(_that.address,_that.latitude,_that.longitude,_that.addressIsPlusCode);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioDestinationSetup extends TenvioDestinationSetup {
   _TenvioDestinationSetup({this.address = '', this.latitude, this.longitude, this.addressIsPlusCode = false}): super._();
  factory _TenvioDestinationSetup.fromJson(Map<String, dynamic> json) => _$TenvioDestinationSetupFromJson(json);

/// [address] is the address of the destination. Defaults to an empty string.
@override@JsonKey()  String address;
/// [latitude] is the latitude of the destination.
@override  double? latitude;
/// [longitude] is the longitude of the destination.
@override  double? longitude;
/// [addressIsPlusCode] indicates if the [address] is a plus code. Defaults to `false`.
@override@JsonKey()  bool addressIsPlusCode;

/// Create a copy of TenvioDestinationSetup
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioDestinationSetupCopyWith<_TenvioDestinationSetup> get copyWith => __$TenvioDestinationSetupCopyWithImpl<_TenvioDestinationSetup>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioDestinationSetupToJson(this, );
}



@override
String toString() {
  return 'TenvioDestinationSetup(address: $address, latitude: $latitude, longitude: $longitude, addressIsPlusCode: $addressIsPlusCode)';
}


}

/// @nodoc
abstract mixin class _$TenvioDestinationSetupCopyWith<$Res> implements $TenvioDestinationSetupCopyWith<$Res> {
  factory _$TenvioDestinationSetupCopyWith(_TenvioDestinationSetup value, $Res Function(_TenvioDestinationSetup) _then) = __$TenvioDestinationSetupCopyWithImpl;
@override @useResult
$Res call({
 String address, double? latitude, double? longitude, bool addressIsPlusCode
});




}
/// @nodoc
class __$TenvioDestinationSetupCopyWithImpl<$Res>
    implements _$TenvioDestinationSetupCopyWith<$Res> {
  __$TenvioDestinationSetupCopyWithImpl(this._self, this._then);

  final _TenvioDestinationSetup _self;
  final $Res Function(_TenvioDestinationSetup) _then;

/// Create a copy of TenvioDestinationSetup
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? address = null,Object? latitude = freezed,Object? longitude = freezed,Object? addressIsPlusCode = null,}) {
  return _then(_TenvioDestinationSetup(
address: null == address ? _self.address : address // ignore: cast_nullable_to_non_nullable
as String,latitude: freezed == latitude ? _self.latitude : latitude // ignore: cast_nullable_to_non_nullable
as double?,longitude: freezed == longitude ? _self.longitude : longitude // ignore: cast_nullable_to_non_nullable
as double?,addressIsPlusCode: null == addressIsPlusCode ? _self.addressIsPlusCode : addressIsPlusCode // ignore: cast_nullable_to_non_nullable
as bool,
  ));
}


}


/// @nodoc
mixin _$TenvioDispatchGuide {

/// [id] is the unique identifier of the dispatch guide.
 String get id;/// [ownerId] is the identifier of the owner of the dispatch guide.
 String? get ownerId;/// [status] is the status of the dispatch guide.
@JsonKey(unknownEnumValue: TenvioDispatchGuideStatus.unknown) TenvioDispatchGuideStatus get status;/// [qrCode] is the QR code of the dispatch guide.
 String? get qrCode;/// [warehouse] is the warehouse where the dispatch guide was created.
@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? get warehouse;/// [warehouseId] is the identifier of the warehouse where the dispatch guide was created.
 String? get warehouseId;/// [driver] is the driver assigned to the dispatch guide.
 TenvioDriver? get driver;/// [driverId] is the identifier of the driver assigned to the dispatch guide.
 String? get driverId;/// [loader] is the user assigned to load the dispatch guide.
 User? get loader;/// [loaderId] is the identifier of the user assigned to load the dispatch guide.
 String? get loaderId;/// [packages] are the packages of the dispatch guide.
 List<TenvioPackage> get packages;/// [packagesIds] are the identifiers of the packages of the dispatch guide.
 List<String> get packagesIds;/// [hasRoute] indicates if the dispatch guide has a hardcoded route.
 bool get hasRoute;/// [route] is the hardcoded route: the identifiers of the packages, ordered by the delivery sequence.
 List<String> get route;/// [createdAt] is the date when the dispatch guide was created.
@TimestampConverter() DateTime get createdAt;/// [updatedAt] is the date when the dispatch guide was last updated.
@TimestampConverter() DateTime get updatedAt;
/// Create a copy of TenvioDispatchGuide
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioDispatchGuideCopyWith<TenvioDispatchGuide> get copyWith => _$TenvioDispatchGuideCopyWithImpl<TenvioDispatchGuide>(this as TenvioDispatchGuide, _$identity);

  /// Serializes this TenvioDispatchGuide to a JSON map.
  Map<String, dynamic> toJson();


@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is TenvioDispatchGuide&&(identical(other.id, id) || other.id == id)&&(identical(other.ownerId, ownerId) || other.ownerId == ownerId)&&(identical(other.status, status) || other.status == status)&&(identical(other.qrCode, qrCode) || other.qrCode == qrCode)&&(identical(other.warehouse, warehouse) || other.warehouse == warehouse)&&(identical(other.warehouseId, warehouseId) || other.warehouseId == warehouseId)&&(identical(other.driver, driver) || other.driver == driver)&&(identical(other.driverId, driverId) || other.driverId == driverId)&&(identical(other.loader, loader) || other.loader == loader)&&(identical(other.loaderId, loaderId) || other.loaderId == loaderId)&&const DeepCollectionEquality().equals(other.packages, packages)&&const DeepCollectionEquality().equals(other.packagesIds, packagesIds)&&(identical(other.hasRoute, hasRoute) || other.hasRoute == hasRoute)&&const DeepCollectionEquality().equals(other.route, route)&&(identical(other.createdAt, createdAt) || other.createdAt == createdAt)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,id,ownerId,status,qrCode,warehouse,warehouseId,driver,driverId,loader,loaderId,const DeepCollectionEquality().hash(packages),const DeepCollectionEquality().hash(packagesIds),hasRoute,const DeepCollectionEquality().hash(route),createdAt,updatedAt);

@override
String toString() {
  return 'TenvioDispatchGuide(id: $id, ownerId: $ownerId, status: $status, qrCode: $qrCode, warehouse: $warehouse, warehouseId: $warehouseId, driver: $driver, driverId: $driverId, loader: $loader, loaderId: $loaderId, packages: $packages, packagesIds: $packagesIds, hasRoute: $hasRoute, route: $route, createdAt: $createdAt, updatedAt: $updatedAt)';
}


}

/// @nodoc
abstract mixin class $TenvioDispatchGuideCopyWith<$Res>  {
  factory $TenvioDispatchGuideCopyWith(TenvioDispatchGuide value, $Res Function(TenvioDispatchGuide) _then) = _$TenvioDispatchGuideCopyWithImpl;
@useResult
$Res call({
 String id, String? ownerId,@JsonKey(unknownEnumValue: TenvioDispatchGuideStatus.unknown) TenvioDispatchGuideStatus status, String? qrCode,@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? warehouse, String? warehouseId, TenvioDriver? driver, String? driverId, User? loader, String? loaderId, List<TenvioPackage> packages, List<String> packagesIds, bool hasRoute, List<String> route,@TimestampConverter() DateTime createdAt,@TimestampConverter() DateTime updatedAt
});


$AssetCopyWith<$Res>? get warehouse;$TenvioDriverCopyWith<$Res>? get driver;$UserCopyWith<$Res>? get loader;

}
/// @nodoc
class _$TenvioDispatchGuideCopyWithImpl<$Res>
    implements $TenvioDispatchGuideCopyWith<$Res> {
  _$TenvioDispatchGuideCopyWithImpl(this._self, this._then);

  final TenvioDispatchGuide _self;
  final $Res Function(TenvioDispatchGuide) _then;

/// Create a copy of TenvioDispatchGuide
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? id = null,Object? ownerId = freezed,Object? status = null,Object? qrCode = freezed,Object? warehouse = freezed,Object? warehouseId = freezed,Object? driver = freezed,Object? driverId = freezed,Object? loader = freezed,Object? loaderId = freezed,Object? packages = null,Object? packagesIds = null,Object? hasRoute = null,Object? route = null,Object? createdAt = null,Object? updatedAt = null,}) {
  return _then(_self.copyWith(
id: null == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String,ownerId: freezed == ownerId ? _self.ownerId : ownerId // ignore: cast_nullable_to_non_nullable
as String?,status: null == status ? _self.status : status // ignore: cast_nullable_to_non_nullable
as TenvioDispatchGuideStatus,qrCode: freezed == qrCode ? _self.qrCode : qrCode // ignore: cast_nullable_to_non_nullable
as String?,warehouse: freezed == warehouse ? _self.warehouse : warehouse // ignore: cast_nullable_to_non_nullable
as Asset?,warehouseId: freezed == warehouseId ? _self.warehouseId : warehouseId // ignore: cast_nullable_to_non_nullable
as String?,driver: freezed == driver ? _self.driver : driver // ignore: cast_nullable_to_non_nullable
as TenvioDriver?,driverId: freezed == driverId ? _self.driverId : driverId // ignore: cast_nullable_to_non_nullable
as String?,loader: freezed == loader ? _self.loader : loader // ignore: cast_nullable_to_non_nullable
as User?,loaderId: freezed == loaderId ? _self.loaderId : loaderId // ignore: cast_nullable_to_non_nullable
as String?,packages: null == packages ? _self.packages : packages // ignore: cast_nullable_to_non_nullable
as List<TenvioPackage>,packagesIds: null == packagesIds ? _self.packagesIds : packagesIds // ignore: cast_nullable_to_non_nullable
as List<String>,hasRoute: null == hasRoute ? _self.hasRoute : hasRoute // ignore: cast_nullable_to_non_nullable
as bool,route: null == route ? _self.route : route // ignore: cast_nullable_to_non_nullable
as List<String>,createdAt: null == createdAt ? _self.createdAt : createdAt // ignore: cast_nullable_to_non_nullable
as DateTime,updatedAt: null == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime,
  ));
}
/// Create a copy of TenvioDispatchGuide
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$AssetCopyWith<$Res>? get warehouse {
    if (_self.warehouse == null) {
    return null;
  }

  return $AssetCopyWith<$Res>(_self.warehouse!, (value) {
    return _then(_self.copyWith(warehouse: value));
  });
}/// Create a copy of TenvioDispatchGuide
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioDriverCopyWith<$Res>? get driver {
    if (_self.driver == null) {
    return null;
  }

  return $TenvioDriverCopyWith<$Res>(_self.driver!, (value) {
    return _then(_self.copyWith(driver: value));
  });
}/// Create a copy of TenvioDispatchGuide
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$UserCopyWith<$Res>? get loader {
    if (_self.loader == null) {
    return null;
  }

  return $UserCopyWith<$Res>(_self.loader!, (value) {
    return _then(_self.copyWith(loader: value));
  });
}
}


/// Adds pattern-matching-related methods to [TenvioDispatchGuide].
extension TenvioDispatchGuidePatterns on TenvioDispatchGuide {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioDispatchGuide value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioDispatchGuide() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioDispatchGuide value)  $default,){
final _that = this;
switch (_that) {
case _TenvioDispatchGuide():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioDispatchGuide value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioDispatchGuide() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String id,  String? ownerId, @JsonKey(unknownEnumValue: TenvioDispatchGuideStatus.unknown)  TenvioDispatchGuideStatus status,  String? qrCode, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? warehouse,  String? warehouseId,  TenvioDriver? driver,  String? driverId,  User? loader,  String? loaderId,  List<TenvioPackage> packages,  List<String> packagesIds,  bool hasRoute,  List<String> route, @TimestampConverter()  DateTime createdAt, @TimestampConverter()  DateTime updatedAt)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioDispatchGuide() when $default != null:
return $default(_that.id,_that.ownerId,_that.status,_that.qrCode,_that.warehouse,_that.warehouseId,_that.driver,_that.driverId,_that.loader,_that.loaderId,_that.packages,_that.packagesIds,_that.hasRoute,_that.route,_that.createdAt,_that.updatedAt);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String id,  String? ownerId, @JsonKey(unknownEnumValue: TenvioDispatchGuideStatus.unknown)  TenvioDispatchGuideStatus status,  String? qrCode, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? warehouse,  String? warehouseId,  TenvioDriver? driver,  String? driverId,  User? loader,  String? loaderId,  List<TenvioPackage> packages,  List<String> packagesIds,  bool hasRoute,  List<String> route, @TimestampConverter()  DateTime createdAt, @TimestampConverter()  DateTime updatedAt)  $default,) {final _that = this;
switch (_that) {
case _TenvioDispatchGuide():
return $default(_that.id,_that.ownerId,_that.status,_that.qrCode,_that.warehouse,_that.warehouseId,_that.driver,_that.driverId,_that.loader,_that.loaderId,_that.packages,_that.packagesIds,_that.hasRoute,_that.route,_that.createdAt,_that.updatedAt);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String id,  String? ownerId, @JsonKey(unknownEnumValue: TenvioDispatchGuideStatus.unknown)  TenvioDispatchGuideStatus status,  String? qrCode, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? warehouse,  String? warehouseId,  TenvioDriver? driver,  String? driverId,  User? loader,  String? loaderId,  List<TenvioPackage> packages,  List<String> packagesIds,  bool hasRoute,  List<String> route, @TimestampConverter()  DateTime createdAt, @TimestampConverter()  DateTime updatedAt)?  $default,) {final _that = this;
switch (_that) {
case _TenvioDispatchGuide() when $default != null:
return $default(_that.id,_that.ownerId,_that.status,_that.qrCode,_that.warehouse,_that.warehouseId,_that.driver,_that.driverId,_that.loader,_that.loaderId,_that.packages,_that.packagesIds,_that.hasRoute,_that.route,_that.createdAt,_that.updatedAt);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioDispatchGuide extends TenvioDispatchGuide {
  const _TenvioDispatchGuide({required this.id, this.ownerId, @JsonKey(unknownEnumValue: TenvioDispatchGuideStatus.unknown) required this.status, this.qrCode, @JsonKey(fromJson: _tenvioWarehouseFromJson) this.warehouse, this.warehouseId, this.driver, this.driverId, this.loader, this.loaderId, this.packages = const [], this.packagesIds = const [], this.hasRoute = false, this.route = const [], @TimestampConverter() required this.createdAt, @TimestampConverter() required this.updatedAt}): super._();
  factory _TenvioDispatchGuide.fromJson(Map<String, dynamic> json) => _$TenvioDispatchGuideFromJson(json);

/// [id] is the unique identifier of the dispatch guide.
@override final  String id;
/// [ownerId] is the identifier of the owner of the dispatch guide.
@override final  String? ownerId;
/// [status] is the status of the dispatch guide.
@override@JsonKey(unknownEnumValue: TenvioDispatchGuideStatus.unknown) final  TenvioDispatchGuideStatus status;
/// [qrCode] is the QR code of the dispatch guide.
@override final  String? qrCode;
/// [warehouse] is the warehouse where the dispatch guide was created.
@override@JsonKey(fromJson: _tenvioWarehouseFromJson) final  Asset? warehouse;
/// [warehouseId] is the identifier of the warehouse where the dispatch guide was created.
@override final  String? warehouseId;
/// [driver] is the driver assigned to the dispatch guide.
@override final  TenvioDriver? driver;
/// [driverId] is the identifier of the driver assigned to the dispatch guide.
@override final  String? driverId;
/// [loader] is the user assigned to load the dispatch guide.
@override final  User? loader;
/// [loaderId] is the identifier of the user assigned to load the dispatch guide.
@override final  String? loaderId;
/// [packages] are the packages of the dispatch guide.
@override@JsonKey() final  List<TenvioPackage> packages;
/// [packagesIds] are the identifiers of the packages of the dispatch guide.
@override@JsonKey() final  List<String> packagesIds;
/// [hasRoute] indicates if the dispatch guide has a hardcoded route.
@override@JsonKey() final  bool hasRoute;
/// [route] is the hardcoded route: the identifiers of the packages, ordered by the delivery sequence.
@override@JsonKey() final  List<String> route;
/// [createdAt] is the date when the dispatch guide was created.
@override@TimestampConverter() final  DateTime createdAt;
/// [updatedAt] is the date when the dispatch guide was last updated.
@override@TimestampConverter() final  DateTime updatedAt;

/// Create a copy of TenvioDispatchGuide
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioDispatchGuideCopyWith<_TenvioDispatchGuide> get copyWith => __$TenvioDispatchGuideCopyWithImpl<_TenvioDispatchGuide>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioDispatchGuideToJson(this, );
}

@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is _TenvioDispatchGuide&&(identical(other.id, id) || other.id == id)&&(identical(other.ownerId, ownerId) || other.ownerId == ownerId)&&(identical(other.status, status) || other.status == status)&&(identical(other.qrCode, qrCode) || other.qrCode == qrCode)&&(identical(other.warehouse, warehouse) || other.warehouse == warehouse)&&(identical(other.warehouseId, warehouseId) || other.warehouseId == warehouseId)&&(identical(other.driver, driver) || other.driver == driver)&&(identical(other.driverId, driverId) || other.driverId == driverId)&&(identical(other.loader, loader) || other.loader == loader)&&(identical(other.loaderId, loaderId) || other.loaderId == loaderId)&&const DeepCollectionEquality().equals(other.packages, packages)&&const DeepCollectionEquality().equals(other.packagesIds, packagesIds)&&(identical(other.hasRoute, hasRoute) || other.hasRoute == hasRoute)&&const DeepCollectionEquality().equals(other.route, route)&&(identical(other.createdAt, createdAt) || other.createdAt == createdAt)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,id,ownerId,status,qrCode,warehouse,warehouseId,driver,driverId,loader,loaderId,const DeepCollectionEquality().hash(packages),const DeepCollectionEquality().hash(packagesIds),hasRoute,const DeepCollectionEquality().hash(route),createdAt,updatedAt);

@override
String toString() {
  return 'TenvioDispatchGuide(id: $id, ownerId: $ownerId, status: $status, qrCode: $qrCode, warehouse: $warehouse, warehouseId: $warehouseId, driver: $driver, driverId: $driverId, loader: $loader, loaderId: $loaderId, packages: $packages, packagesIds: $packagesIds, hasRoute: $hasRoute, route: $route, createdAt: $createdAt, updatedAt: $updatedAt)';
}


}

/// @nodoc
abstract mixin class _$TenvioDispatchGuideCopyWith<$Res> implements $TenvioDispatchGuideCopyWith<$Res> {
  factory _$TenvioDispatchGuideCopyWith(_TenvioDispatchGuide value, $Res Function(_TenvioDispatchGuide) _then) = __$TenvioDispatchGuideCopyWithImpl;
@override @useResult
$Res call({
 String id, String? ownerId,@JsonKey(unknownEnumValue: TenvioDispatchGuideStatus.unknown) TenvioDispatchGuideStatus status, String? qrCode,@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? warehouse, String? warehouseId, TenvioDriver? driver, String? driverId, User? loader, String? loaderId, List<TenvioPackage> packages, List<String> packagesIds, bool hasRoute, List<String> route,@TimestampConverter() DateTime createdAt,@TimestampConverter() DateTime updatedAt
});


@override $AssetCopyWith<$Res>? get warehouse;@override $TenvioDriverCopyWith<$Res>? get driver;@override $UserCopyWith<$Res>? get loader;

}
/// @nodoc
class __$TenvioDispatchGuideCopyWithImpl<$Res>
    implements _$TenvioDispatchGuideCopyWith<$Res> {
  __$TenvioDispatchGuideCopyWithImpl(this._self, this._then);

  final _TenvioDispatchGuide _self;
  final $Res Function(_TenvioDispatchGuide) _then;

/// Create a copy of TenvioDispatchGuide
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? id = null,Object? ownerId = freezed,Object? status = null,Object? qrCode = freezed,Object? warehouse = freezed,Object? warehouseId = freezed,Object? driver = freezed,Object? driverId = freezed,Object? loader = freezed,Object? loaderId = freezed,Object? packages = null,Object? packagesIds = null,Object? hasRoute = null,Object? route = null,Object? createdAt = null,Object? updatedAt = null,}) {
  return _then(_TenvioDispatchGuide(
id: null == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String,ownerId: freezed == ownerId ? _self.ownerId : ownerId // ignore: cast_nullable_to_non_nullable
as String?,status: null == status ? _self.status : status // ignore: cast_nullable_to_non_nullable
as TenvioDispatchGuideStatus,qrCode: freezed == qrCode ? _self.qrCode : qrCode // ignore: cast_nullable_to_non_nullable
as String?,warehouse: freezed == warehouse ? _self.warehouse : warehouse // ignore: cast_nullable_to_non_nullable
as Asset?,warehouseId: freezed == warehouseId ? _self.warehouseId : warehouseId // ignore: cast_nullable_to_non_nullable
as String?,driver: freezed == driver ? _self.driver : driver // ignore: cast_nullable_to_non_nullable
as TenvioDriver?,driverId: freezed == driverId ? _self.driverId : driverId // ignore: cast_nullable_to_non_nullable
as String?,loader: freezed == loader ? _self.loader : loader // ignore: cast_nullable_to_non_nullable
as User?,loaderId: freezed == loaderId ? _self.loaderId : loaderId // ignore: cast_nullable_to_non_nullable
as String?,packages: null == packages ? _self.packages : packages // ignore: cast_nullable_to_non_nullable
as List<TenvioPackage>,packagesIds: null == packagesIds ? _self.packagesIds : packagesIds // ignore: cast_nullable_to_non_nullable
as List<String>,hasRoute: null == hasRoute ? _self.hasRoute : hasRoute // ignore: cast_nullable_to_non_nullable
as bool,route: null == route ? _self.route : route // ignore: cast_nullable_to_non_nullable
as List<String>,createdAt: null == createdAt ? _self.createdAt : createdAt // ignore: cast_nullable_to_non_nullable
as DateTime,updatedAt: null == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime,
  ));
}

/// Create a copy of TenvioDispatchGuide
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$AssetCopyWith<$Res>? get warehouse {
    if (_self.warehouse == null) {
    return null;
  }

  return $AssetCopyWith<$Res>(_self.warehouse!, (value) {
    return _then(_self.copyWith(warehouse: value));
  });
}/// Create a copy of TenvioDispatchGuide
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioDriverCopyWith<$Res>? get driver {
    if (_self.driver == null) {
    return null;
  }

  return $TenvioDriverCopyWith<$Res>(_self.driver!, (value) {
    return _then(_self.copyWith(driver: value));
  });
}/// Create a copy of TenvioDispatchGuide
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$UserCopyWith<$Res>? get loader {
    if (_self.loader == null) {
    return null;
  }

  return $UserCopyWith<$Res>(_self.loader!, (value) {
    return _then(_self.copyWith(loader: value));
  });
}
}


/// @nodoc
mixin _$TenvioDispatchGuideInput {

/// [id] is the unique identifier of the dispatch guide. Required to [save].
 String? get id;/// [id] is the unique identifier of the dispatch guide. Required to [save].
 set id(String? value);/// [driverId] is the identifier of the driver assigned to the dispatch guide.
 String? get driverId;/// [driverId] is the identifier of the driver assigned to the dispatch guide.
 set driverId(String? value);/// [loaderId] is the identifier of the user assigned to load the dispatch guide.
 String? get loaderId;/// [loaderId] is the identifier of the user assigned to load the dispatch guide.
 set loaderId(String? value);/// [hasRoute] indicates if the dispatch guide has a hardcoded route. Defaults to `false`.
 bool get hasRoute;/// [hasRoute] indicates if the dispatch guide has a hardcoded route. Defaults to `false`.
 set hasRoute(bool value);/// [route] is the hardcoded route: the identifiers of the packages, ordered by the delivery sequence. Defaults to an
/// empty list.
 List<String> get route;/// [route] is the hardcoded route: the identifiers of the packages, ordered by the delivery sequence. Defaults to an
/// empty list.
 set route(List<String> value);/// [packagesIds] are the identifiers of the packages of the dispatch guide. Defaults to an empty list.
 List<String> get packagesIds;/// [packagesIds] are the identifiers of the packages of the dispatch guide. Defaults to an empty list.
 set packagesIds(List<String> value);
/// Create a copy of TenvioDispatchGuideInput
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioDispatchGuideInputCopyWith<TenvioDispatchGuideInput> get copyWith => _$TenvioDispatchGuideInputCopyWithImpl<TenvioDispatchGuideInput>(this as TenvioDispatchGuideInput, _$identity);

  /// Serializes this TenvioDispatchGuideInput to a JSON map.
  Map<String, dynamic> toJson();




@override
String toString() {
  return 'TenvioDispatchGuideInput(id: $id, driverId: $driverId, loaderId: $loaderId, hasRoute: $hasRoute, route: $route, packagesIds: $packagesIds)';
}


}

/// @nodoc
abstract mixin class $TenvioDispatchGuideInputCopyWith<$Res>  {
  factory $TenvioDispatchGuideInputCopyWith(TenvioDispatchGuideInput value, $Res Function(TenvioDispatchGuideInput) _then) = _$TenvioDispatchGuideInputCopyWithImpl;
@useResult
$Res call({
 String? id, String? driverId, String? loaderId, bool hasRoute, List<String> route, List<String> packagesIds
});




}
/// @nodoc
class _$TenvioDispatchGuideInputCopyWithImpl<$Res>
    implements $TenvioDispatchGuideInputCopyWith<$Res> {
  _$TenvioDispatchGuideInputCopyWithImpl(this._self, this._then);

  final TenvioDispatchGuideInput _self;
  final $Res Function(TenvioDispatchGuideInput) _then;

/// Create a copy of TenvioDispatchGuideInput
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? id = freezed,Object? driverId = freezed,Object? loaderId = freezed,Object? hasRoute = null,Object? route = null,Object? packagesIds = null,}) {
  return _then(_self.copyWith(
id: freezed == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String?,driverId: freezed == driverId ? _self.driverId : driverId // ignore: cast_nullable_to_non_nullable
as String?,loaderId: freezed == loaderId ? _self.loaderId : loaderId // ignore: cast_nullable_to_non_nullable
as String?,hasRoute: null == hasRoute ? _self.hasRoute : hasRoute // ignore: cast_nullable_to_non_nullable
as bool,route: null == route ? _self.route : route // ignore: cast_nullable_to_non_nullable
as List<String>,packagesIds: null == packagesIds ? _self.packagesIds : packagesIds // ignore: cast_nullable_to_non_nullable
as List<String>,
  ));
}

}


/// Adds pattern-matching-related methods to [TenvioDispatchGuideInput].
extension TenvioDispatchGuideInputPatterns on TenvioDispatchGuideInput {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioDispatchGuideInput value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioDispatchGuideInput() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioDispatchGuideInput value)  $default,){
final _that = this;
switch (_that) {
case _TenvioDispatchGuideInput():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioDispatchGuideInput value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioDispatchGuideInput() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String? id,  String? driverId,  String? loaderId,  bool hasRoute,  List<String> route,  List<String> packagesIds)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioDispatchGuideInput() when $default != null:
return $default(_that.id,_that.driverId,_that.loaderId,_that.hasRoute,_that.route,_that.packagesIds);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String? id,  String? driverId,  String? loaderId,  bool hasRoute,  List<String> route,  List<String> packagesIds)  $default,) {final _that = this;
switch (_that) {
case _TenvioDispatchGuideInput():
return $default(_that.id,_that.driverId,_that.loaderId,_that.hasRoute,_that.route,_that.packagesIds);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String? id,  String? driverId,  String? loaderId,  bool hasRoute,  List<String> route,  List<String> packagesIds)?  $default,) {final _that = this;
switch (_that) {
case _TenvioDispatchGuideInput() when $default != null:
return $default(_that.id,_that.driverId,_that.loaderId,_that.hasRoute,_that.route,_that.packagesIds);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioDispatchGuideInput extends TenvioDispatchGuideInput {
   _TenvioDispatchGuideInput({this.id, this.driverId, this.loaderId, this.hasRoute = false, this.route = const [], this.packagesIds = const []}): super._();
  factory _TenvioDispatchGuideInput.fromJson(Map<String, dynamic> json) => _$TenvioDispatchGuideInputFromJson(json);

/// [id] is the unique identifier of the dispatch guide. Required to [save].
@override  String? id;
/// [driverId] is the identifier of the driver assigned to the dispatch guide.
@override  String? driverId;
/// [loaderId] is the identifier of the user assigned to load the dispatch guide.
@override  String? loaderId;
/// [hasRoute] indicates if the dispatch guide has a hardcoded route. Defaults to `false`.
@override@JsonKey()  bool hasRoute;
/// [route] is the hardcoded route: the identifiers of the packages, ordered by the delivery sequence. Defaults to an
/// empty list.
@override@JsonKey()  List<String> route;
/// [packagesIds] are the identifiers of the packages of the dispatch guide. Defaults to an empty list.
@override@JsonKey()  List<String> packagesIds;

/// Create a copy of TenvioDispatchGuideInput
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioDispatchGuideInputCopyWith<_TenvioDispatchGuideInput> get copyWith => __$TenvioDispatchGuideInputCopyWithImpl<_TenvioDispatchGuideInput>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioDispatchGuideInputToJson(this, );
}



@override
String toString() {
  return 'TenvioDispatchGuideInput(id: $id, driverId: $driverId, loaderId: $loaderId, hasRoute: $hasRoute, route: $route, packagesIds: $packagesIds)';
}


}

/// @nodoc
abstract mixin class _$TenvioDispatchGuideInputCopyWith<$Res> implements $TenvioDispatchGuideInputCopyWith<$Res> {
  factory _$TenvioDispatchGuideInputCopyWith(_TenvioDispatchGuideInput value, $Res Function(_TenvioDispatchGuideInput) _then) = __$TenvioDispatchGuideInputCopyWithImpl;
@override @useResult
$Res call({
 String? id, String? driverId, String? loaderId, bool hasRoute, List<String> route, List<String> packagesIds
});




}
/// @nodoc
class __$TenvioDispatchGuideInputCopyWithImpl<$Res>
    implements _$TenvioDispatchGuideInputCopyWith<$Res> {
  __$TenvioDispatchGuideInputCopyWithImpl(this._self, this._then);

  final _TenvioDispatchGuideInput _self;
  final $Res Function(_TenvioDispatchGuideInput) _then;

/// Create a copy of TenvioDispatchGuideInput
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? id = freezed,Object? driverId = freezed,Object? loaderId = freezed,Object? hasRoute = null,Object? route = null,Object? packagesIds = null,}) {
  return _then(_TenvioDispatchGuideInput(
id: freezed == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String?,driverId: freezed == driverId ? _self.driverId : driverId // ignore: cast_nullable_to_non_nullable
as String?,loaderId: freezed == loaderId ? _self.loaderId : loaderId // ignore: cast_nullable_to_non_nullable
as String?,hasRoute: null == hasRoute ? _self.hasRoute : hasRoute // ignore: cast_nullable_to_non_nullable
as bool,route: null == route ? _self.route : route // ignore: cast_nullable_to_non_nullable
as List<String>,packagesIds: null == packagesIds ? _self.packagesIds : packagesIds // ignore: cast_nullable_to_non_nullable
as List<String>,
  ));
}


}


/// @nodoc
mixin _$TenvioDriver {

/// [id] is the unique identifier of the driver.
 String get id;/// [name] is the name of the driver.
 String? get name;/// [email] is the email of the driver.
 String? get email;/// [username] is the username of the driver. It is used to log in and it is the ident of the device.
 String? get username;/// [createdAt] is the date and time when the driver was created.
@TimestampOrNullConverter() DateTime? get createdAt;/// [updatedAt] is the date and time when the driver was last updated.
@TimestampOrNullConverter() DateTime? get updatedAt;/// [telemetry] is the last message received from the driver's device.
 DeviceTelemetry? get telemetry;/// [maskedDeviceId] is the masked identifier of the device of the driver.
 String? get maskedDeviceId;/// [app] is the app that the driver is linked to.
 RegisteredApp? get app;/// [mqttToken] is the token to subscribe to the realtime topic of the driver.
 String? get mqttToken;/// [token] is the API token of the driver.
 Token? get token;/// [originalId] is the original identifier of the driver.
 String? get originalId;
/// Create a copy of TenvioDriver
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioDriverCopyWith<TenvioDriver> get copyWith => _$TenvioDriverCopyWithImpl<TenvioDriver>(this as TenvioDriver, _$identity);

  /// Serializes this TenvioDriver to a JSON map.
  Map<String, dynamic> toJson();


@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is TenvioDriver&&(identical(other.id, id) || other.id == id)&&(identical(other.name, name) || other.name == name)&&(identical(other.email, email) || other.email == email)&&(identical(other.username, username) || other.username == username)&&(identical(other.createdAt, createdAt) || other.createdAt == createdAt)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt)&&(identical(other.telemetry, telemetry) || other.telemetry == telemetry)&&(identical(other.maskedDeviceId, maskedDeviceId) || other.maskedDeviceId == maskedDeviceId)&&(identical(other.app, app) || other.app == app)&&(identical(other.mqttToken, mqttToken) || other.mqttToken == mqttToken)&&(identical(other.token, token) || other.token == token)&&(identical(other.originalId, originalId) || other.originalId == originalId));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,id,name,email,username,createdAt,updatedAt,telemetry,maskedDeviceId,app,mqttToken,token,originalId);

@override
String toString() {
  return 'TenvioDriver(id: $id, name: $name, email: $email, username: $username, createdAt: $createdAt, updatedAt: $updatedAt, telemetry: $telemetry, maskedDeviceId: $maskedDeviceId, app: $app, mqttToken: $mqttToken, token: $token, originalId: $originalId)';
}


}

/// @nodoc
abstract mixin class $TenvioDriverCopyWith<$Res>  {
  factory $TenvioDriverCopyWith(TenvioDriver value, $Res Function(TenvioDriver) _then) = _$TenvioDriverCopyWithImpl;
@useResult
$Res call({
 String id, String? name, String? email, String? username,@TimestampOrNullConverter() DateTime? createdAt,@TimestampOrNullConverter() DateTime? updatedAt, DeviceTelemetry? telemetry, String? maskedDeviceId, RegisteredApp? app, String? mqttToken, Token? token, String? originalId
});


$DeviceTelemetryCopyWith<$Res>? get telemetry;$RegisteredAppCopyWith<$Res>? get app;$TokenCopyWith<$Res>? get token;

}
/// @nodoc
class _$TenvioDriverCopyWithImpl<$Res>
    implements $TenvioDriverCopyWith<$Res> {
  _$TenvioDriverCopyWithImpl(this._self, this._then);

  final TenvioDriver _self;
  final $Res Function(TenvioDriver) _then;

/// Create a copy of TenvioDriver
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? id = null,Object? name = freezed,Object? email = freezed,Object? username = freezed,Object? createdAt = freezed,Object? updatedAt = freezed,Object? telemetry = freezed,Object? maskedDeviceId = freezed,Object? app = freezed,Object? mqttToken = freezed,Object? token = freezed,Object? originalId = freezed,}) {
  return _then(_self.copyWith(
id: null == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String,name: freezed == name ? _self.name : name // ignore: cast_nullable_to_non_nullable
as String?,email: freezed == email ? _self.email : email // ignore: cast_nullable_to_non_nullable
as String?,username: freezed == username ? _self.username : username // ignore: cast_nullable_to_non_nullable
as String?,createdAt: freezed == createdAt ? _self.createdAt : createdAt // ignore: cast_nullable_to_non_nullable
as DateTime?,updatedAt: freezed == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime?,telemetry: freezed == telemetry ? _self.telemetry : telemetry // ignore: cast_nullable_to_non_nullable
as DeviceTelemetry?,maskedDeviceId: freezed == maskedDeviceId ? _self.maskedDeviceId : maskedDeviceId // ignore: cast_nullable_to_non_nullable
as String?,app: freezed == app ? _self.app : app // ignore: cast_nullable_to_non_nullable
as RegisteredApp?,mqttToken: freezed == mqttToken ? _self.mqttToken : mqttToken // ignore: cast_nullable_to_non_nullable
as String?,token: freezed == token ? _self.token : token // ignore: cast_nullable_to_non_nullable
as Token?,originalId: freezed == originalId ? _self.originalId : originalId // ignore: cast_nullable_to_non_nullable
as String?,
  ));
}
/// Create a copy of TenvioDriver
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$DeviceTelemetryCopyWith<$Res>? get telemetry {
    if (_self.telemetry == null) {
    return null;
  }

  return $DeviceTelemetryCopyWith<$Res>(_self.telemetry!, (value) {
    return _then(_self.copyWith(telemetry: value));
  });
}/// Create a copy of TenvioDriver
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$RegisteredAppCopyWith<$Res>? get app {
    if (_self.app == null) {
    return null;
  }

  return $RegisteredAppCopyWith<$Res>(_self.app!, (value) {
    return _then(_self.copyWith(app: value));
  });
}/// Create a copy of TenvioDriver
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TokenCopyWith<$Res>? get token {
    if (_self.token == null) {
    return null;
  }

  return $TokenCopyWith<$Res>(_self.token!, (value) {
    return _then(_self.copyWith(token: value));
  });
}
}


/// Adds pattern-matching-related methods to [TenvioDriver].
extension TenvioDriverPatterns on TenvioDriver {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioDriver value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioDriver() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioDriver value)  $default,){
final _that = this;
switch (_that) {
case _TenvioDriver():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioDriver value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioDriver() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String id,  String? name,  String? email,  String? username, @TimestampOrNullConverter()  DateTime? createdAt, @TimestampOrNullConverter()  DateTime? updatedAt,  DeviceTelemetry? telemetry,  String? maskedDeviceId,  RegisteredApp? app,  String? mqttToken,  Token? token,  String? originalId)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioDriver() when $default != null:
return $default(_that.id,_that.name,_that.email,_that.username,_that.createdAt,_that.updatedAt,_that.telemetry,_that.maskedDeviceId,_that.app,_that.mqttToken,_that.token,_that.originalId);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String id,  String? name,  String? email,  String? username, @TimestampOrNullConverter()  DateTime? createdAt, @TimestampOrNullConverter()  DateTime? updatedAt,  DeviceTelemetry? telemetry,  String? maskedDeviceId,  RegisteredApp? app,  String? mqttToken,  Token? token,  String? originalId)  $default,) {final _that = this;
switch (_that) {
case _TenvioDriver():
return $default(_that.id,_that.name,_that.email,_that.username,_that.createdAt,_that.updatedAt,_that.telemetry,_that.maskedDeviceId,_that.app,_that.mqttToken,_that.token,_that.originalId);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String id,  String? name,  String? email,  String? username, @TimestampOrNullConverter()  DateTime? createdAt, @TimestampOrNullConverter()  DateTime? updatedAt,  DeviceTelemetry? telemetry,  String? maskedDeviceId,  RegisteredApp? app,  String? mqttToken,  Token? token,  String? originalId)?  $default,) {final _that = this;
switch (_that) {
case _TenvioDriver() when $default != null:
return $default(_that.id,_that.name,_that.email,_that.username,_that.createdAt,_that.updatedAt,_that.telemetry,_that.maskedDeviceId,_that.app,_that.mqttToken,_that.token,_that.originalId);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioDriver extends TenvioDriver {
  const _TenvioDriver({required this.id, this.name, this.email, this.username, @TimestampOrNullConverter() this.createdAt, @TimestampOrNullConverter() this.updatedAt, this.telemetry, this.maskedDeviceId, this.app, this.mqttToken, this.token, this.originalId}): super._();
  factory _TenvioDriver.fromJson(Map<String, dynamic> json) => _$TenvioDriverFromJson(json);

/// [id] is the unique identifier of the driver.
@override final  String id;
/// [name] is the name of the driver.
@override final  String? name;
/// [email] is the email of the driver.
@override final  String? email;
/// [username] is the username of the driver. It is used to log in and it is the ident of the device.
@override final  String? username;
/// [createdAt] is the date and time when the driver was created.
@override@TimestampOrNullConverter() final  DateTime? createdAt;
/// [updatedAt] is the date and time when the driver was last updated.
@override@TimestampOrNullConverter() final  DateTime? updatedAt;
/// [telemetry] is the last message received from the driver's device.
@override final  DeviceTelemetry? telemetry;
/// [maskedDeviceId] is the masked identifier of the device of the driver.
@override final  String? maskedDeviceId;
/// [app] is the app that the driver is linked to.
@override final  RegisteredApp? app;
/// [mqttToken] is the token to subscribe to the realtime topic of the driver.
@override final  String? mqttToken;
/// [token] is the API token of the driver.
@override final  Token? token;
/// [originalId] is the original identifier of the driver.
@override final  String? originalId;

/// Create a copy of TenvioDriver
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioDriverCopyWith<_TenvioDriver> get copyWith => __$TenvioDriverCopyWithImpl<_TenvioDriver>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioDriverToJson(this, );
}

@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is _TenvioDriver&&(identical(other.id, id) || other.id == id)&&(identical(other.name, name) || other.name == name)&&(identical(other.email, email) || other.email == email)&&(identical(other.username, username) || other.username == username)&&(identical(other.createdAt, createdAt) || other.createdAt == createdAt)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt)&&(identical(other.telemetry, telemetry) || other.telemetry == telemetry)&&(identical(other.maskedDeviceId, maskedDeviceId) || other.maskedDeviceId == maskedDeviceId)&&(identical(other.app, app) || other.app == app)&&(identical(other.mqttToken, mqttToken) || other.mqttToken == mqttToken)&&(identical(other.token, token) || other.token == token)&&(identical(other.originalId, originalId) || other.originalId == originalId));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,id,name,email,username,createdAt,updatedAt,telemetry,maskedDeviceId,app,mqttToken,token,originalId);

@override
String toString() {
  return 'TenvioDriver(id: $id, name: $name, email: $email, username: $username, createdAt: $createdAt, updatedAt: $updatedAt, telemetry: $telemetry, maskedDeviceId: $maskedDeviceId, app: $app, mqttToken: $mqttToken, token: $token, originalId: $originalId)';
}


}

/// @nodoc
abstract mixin class _$TenvioDriverCopyWith<$Res> implements $TenvioDriverCopyWith<$Res> {
  factory _$TenvioDriverCopyWith(_TenvioDriver value, $Res Function(_TenvioDriver) _then) = __$TenvioDriverCopyWithImpl;
@override @useResult
$Res call({
 String id, String? name, String? email, String? username,@TimestampOrNullConverter() DateTime? createdAt,@TimestampOrNullConverter() DateTime? updatedAt, DeviceTelemetry? telemetry, String? maskedDeviceId, RegisteredApp? app, String? mqttToken, Token? token, String? originalId
});


@override $DeviceTelemetryCopyWith<$Res>? get telemetry;@override $RegisteredAppCopyWith<$Res>? get app;@override $TokenCopyWith<$Res>? get token;

}
/// @nodoc
class __$TenvioDriverCopyWithImpl<$Res>
    implements _$TenvioDriverCopyWith<$Res> {
  __$TenvioDriverCopyWithImpl(this._self, this._then);

  final _TenvioDriver _self;
  final $Res Function(_TenvioDriver) _then;

/// Create a copy of TenvioDriver
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? id = null,Object? name = freezed,Object? email = freezed,Object? username = freezed,Object? createdAt = freezed,Object? updatedAt = freezed,Object? telemetry = freezed,Object? maskedDeviceId = freezed,Object? app = freezed,Object? mqttToken = freezed,Object? token = freezed,Object? originalId = freezed,}) {
  return _then(_TenvioDriver(
id: null == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String,name: freezed == name ? _self.name : name // ignore: cast_nullable_to_non_nullable
as String?,email: freezed == email ? _self.email : email // ignore: cast_nullable_to_non_nullable
as String?,username: freezed == username ? _self.username : username // ignore: cast_nullable_to_non_nullable
as String?,createdAt: freezed == createdAt ? _self.createdAt : createdAt // ignore: cast_nullable_to_non_nullable
as DateTime?,updatedAt: freezed == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime?,telemetry: freezed == telemetry ? _self.telemetry : telemetry // ignore: cast_nullable_to_non_nullable
as DeviceTelemetry?,maskedDeviceId: freezed == maskedDeviceId ? _self.maskedDeviceId : maskedDeviceId // ignore: cast_nullable_to_non_nullable
as String?,app: freezed == app ? _self.app : app // ignore: cast_nullable_to_non_nullable
as RegisteredApp?,mqttToken: freezed == mqttToken ? _self.mqttToken : mqttToken // ignore: cast_nullable_to_non_nullable
as String?,token: freezed == token ? _self.token : token // ignore: cast_nullable_to_non_nullable
as Token?,originalId: freezed == originalId ? _self.originalId : originalId // ignore: cast_nullable_to_non_nullable
as String?,
  ));
}

/// Create a copy of TenvioDriver
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$DeviceTelemetryCopyWith<$Res>? get telemetry {
    if (_self.telemetry == null) {
    return null;
  }

  return $DeviceTelemetryCopyWith<$Res>(_self.telemetry!, (value) {
    return _then(_self.copyWith(telemetry: value));
  });
}/// Create a copy of TenvioDriver
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$RegisteredAppCopyWith<$Res>? get app {
    if (_self.app == null) {
    return null;
  }

  return $RegisteredAppCopyWith<$Res>(_self.app!, (value) {
    return _then(_self.copyWith(app: value));
  });
}/// Create a copy of TenvioDriver
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TokenCopyWith<$Res>? get token {
    if (_self.token == null) {
    return null;
  }

  return $TokenCopyWith<$Res>(_self.token!, (value) {
    return _then(_self.copyWith(token: value));
  });
}
}


/// @nodoc
mixin _$TenvioDriverInput {

/// [id] is the unique identifier of the driver, or `null` when creating a new one.
 String? get id;/// [id] is the unique identifier of the driver, or `null` when creating a new one.
 set id(String? value);/// [name] is the name of the driver. Defaults to an empty string.
 String get name;/// [name] is the name of the driver. Defaults to an empty string.
 set name(String value);/// [email] is the email of the driver. Defaults to an empty string.
 String get email;/// [email] is the email of the driver. Defaults to an empty string.
 set email(String value);/// [username] is the username of the driver. Defaults to an empty string.
 String get username;/// [username] is the username of the driver. Defaults to an empty string.
 set username(String value);
/// Create a copy of TenvioDriverInput
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioDriverInputCopyWith<TenvioDriverInput> get copyWith => _$TenvioDriverInputCopyWithImpl<TenvioDriverInput>(this as TenvioDriverInput, _$identity);

  /// Serializes this TenvioDriverInput to a JSON map.
  Map<String, dynamic> toJson();




@override
String toString() {
  return 'TenvioDriverInput(id: $id, name: $name, email: $email, username: $username)';
}


}

/// @nodoc
abstract mixin class $TenvioDriverInputCopyWith<$Res>  {
  factory $TenvioDriverInputCopyWith(TenvioDriverInput value, $Res Function(TenvioDriverInput) _then) = _$TenvioDriverInputCopyWithImpl;
@useResult
$Res call({
 String? id, String name, String email, String username
});




}
/// @nodoc
class _$TenvioDriverInputCopyWithImpl<$Res>
    implements $TenvioDriverInputCopyWith<$Res> {
  _$TenvioDriverInputCopyWithImpl(this._self, this._then);

  final TenvioDriverInput _self;
  final $Res Function(TenvioDriverInput) _then;

/// Create a copy of TenvioDriverInput
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? id = freezed,Object? name = null,Object? email = null,Object? username = null,}) {
  return _then(_self.copyWith(
id: freezed == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String?,name: null == name ? _self.name : name // ignore: cast_nullable_to_non_nullable
as String,email: null == email ? _self.email : email // ignore: cast_nullable_to_non_nullable
as String,username: null == username ? _self.username : username // ignore: cast_nullable_to_non_nullable
as String,
  ));
}

}


/// Adds pattern-matching-related methods to [TenvioDriverInput].
extension TenvioDriverInputPatterns on TenvioDriverInput {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioDriverInput value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioDriverInput() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioDriverInput value)  $default,){
final _that = this;
switch (_that) {
case _TenvioDriverInput():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioDriverInput value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioDriverInput() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String? id,  String name,  String email,  String username)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioDriverInput() when $default != null:
return $default(_that.id,_that.name,_that.email,_that.username);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String? id,  String name,  String email,  String username)  $default,) {final _that = this;
switch (_that) {
case _TenvioDriverInput():
return $default(_that.id,_that.name,_that.email,_that.username);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String? id,  String name,  String email,  String username)?  $default,) {final _that = this;
switch (_that) {
case _TenvioDriverInput() when $default != null:
return $default(_that.id,_that.name,_that.email,_that.username);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioDriverInput extends TenvioDriverInput {
   _TenvioDriverInput({this.id, this.name = '', this.email = '', this.username = ''}): super._();
  factory _TenvioDriverInput.fromJson(Map<String, dynamic> json) => _$TenvioDriverInputFromJson(json);

/// [id] is the unique identifier of the driver, or `null` when creating a new one.
@override  String? id;
/// [name] is the name of the driver. Defaults to an empty string.
@override@JsonKey()  String name;
/// [email] is the email of the driver. Defaults to an empty string.
@override@JsonKey()  String email;
/// [username] is the username of the driver. Defaults to an empty string.
@override@JsonKey()  String username;

/// Create a copy of TenvioDriverInput
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioDriverInputCopyWith<_TenvioDriverInput> get copyWith => __$TenvioDriverInputCopyWithImpl<_TenvioDriverInput>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioDriverInputToJson(this, );
}



@override
String toString() {
  return 'TenvioDriverInput(id: $id, name: $name, email: $email, username: $username)';
}


}

/// @nodoc
abstract mixin class _$TenvioDriverInputCopyWith<$Res> implements $TenvioDriverInputCopyWith<$Res> {
  factory _$TenvioDriverInputCopyWith(_TenvioDriverInput value, $Res Function(_TenvioDriverInput) _then) = __$TenvioDriverInputCopyWithImpl;
@override @useResult
$Res call({
 String? id, String name, String email, String username
});




}
/// @nodoc
class __$TenvioDriverInputCopyWithImpl<$Res>
    implements _$TenvioDriverInputCopyWith<$Res> {
  __$TenvioDriverInputCopyWithImpl(this._self, this._then);

  final _TenvioDriverInput _self;
  final $Res Function(_TenvioDriverInput) _then;

/// Create a copy of TenvioDriverInput
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? id = freezed,Object? name = null,Object? email = null,Object? username = null,}) {
  return _then(_TenvioDriverInput(
id: freezed == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String?,name: null == name ? _self.name : name // ignore: cast_nullable_to_non_nullable
as String,email: null == email ? _self.email : email // ignore: cast_nullable_to_non_nullable
as String,username: null == username ? _self.username : username // ignore: cast_nullable_to_non_nullable
as String,
  ));
}


}


/// @nodoc
mixin _$TenvioHomeDriverItem {

/// [warehouseId] is the identifier of the warehouse.
 String? get warehouseId;/// [warehouse] is the warehouse.
@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? get warehouse;/// [dispatchGuides] is the summary of the dispatch guides in the warehouse.
 List<TenvioHomeDispatchGuideItem> get dispatchGuides;
/// Create a copy of TenvioHomeDriverItem
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioHomeDriverItemCopyWith<TenvioHomeDriverItem> get copyWith => _$TenvioHomeDriverItemCopyWithImpl<TenvioHomeDriverItem>(this as TenvioHomeDriverItem, _$identity);

  /// Serializes this TenvioHomeDriverItem to a JSON map.
  Map<String, dynamic> toJson();


@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is TenvioHomeDriverItem&&(identical(other.warehouseId, warehouseId) || other.warehouseId == warehouseId)&&(identical(other.warehouse, warehouse) || other.warehouse == warehouse)&&const DeepCollectionEquality().equals(other.dispatchGuides, dispatchGuides));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,warehouseId,warehouse,const DeepCollectionEquality().hash(dispatchGuides));

@override
String toString() {
  return 'TenvioHomeDriverItem(warehouseId: $warehouseId, warehouse: $warehouse, dispatchGuides: $dispatchGuides)';
}


}

/// @nodoc
abstract mixin class $TenvioHomeDriverItemCopyWith<$Res>  {
  factory $TenvioHomeDriverItemCopyWith(TenvioHomeDriverItem value, $Res Function(TenvioHomeDriverItem) _then) = _$TenvioHomeDriverItemCopyWithImpl;
@useResult
$Res call({
 String? warehouseId,@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? warehouse, List<TenvioHomeDispatchGuideItem> dispatchGuides
});


$AssetCopyWith<$Res>? get warehouse;

}
/// @nodoc
class _$TenvioHomeDriverItemCopyWithImpl<$Res>
    implements $TenvioHomeDriverItemCopyWith<$Res> {
  _$TenvioHomeDriverItemCopyWithImpl(this._self, this._then);

  final TenvioHomeDriverItem _self;
  final $Res Function(TenvioHomeDriverItem) _then;

/// Create a copy of TenvioHomeDriverItem
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? warehouseId = freezed,Object? warehouse = freezed,Object? dispatchGuides = null,}) {
  return _then(_self.copyWith(
warehouseId: freezed == warehouseId ? _self.warehouseId : warehouseId // ignore: cast_nullable_to_non_nullable
as String?,warehouse: freezed == warehouse ? _self.warehouse : warehouse // ignore: cast_nullable_to_non_nullable
as Asset?,dispatchGuides: null == dispatchGuides ? _self.dispatchGuides : dispatchGuides // ignore: cast_nullable_to_non_nullable
as List<TenvioHomeDispatchGuideItem>,
  ));
}
/// Create a copy of TenvioHomeDriverItem
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$AssetCopyWith<$Res>? get warehouse {
    if (_self.warehouse == null) {
    return null;
  }

  return $AssetCopyWith<$Res>(_self.warehouse!, (value) {
    return _then(_self.copyWith(warehouse: value));
  });
}
}


/// Adds pattern-matching-related methods to [TenvioHomeDriverItem].
extension TenvioHomeDriverItemPatterns on TenvioHomeDriverItem {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioHomeDriverItem value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioHomeDriverItem() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioHomeDriverItem value)  $default,){
final _that = this;
switch (_that) {
case _TenvioHomeDriverItem():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioHomeDriverItem value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioHomeDriverItem() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String? warehouseId, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? warehouse,  List<TenvioHomeDispatchGuideItem> dispatchGuides)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioHomeDriverItem() when $default != null:
return $default(_that.warehouseId,_that.warehouse,_that.dispatchGuides);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String? warehouseId, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? warehouse,  List<TenvioHomeDispatchGuideItem> dispatchGuides)  $default,) {final _that = this;
switch (_that) {
case _TenvioHomeDriverItem():
return $default(_that.warehouseId,_that.warehouse,_that.dispatchGuides);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String? warehouseId, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? warehouse,  List<TenvioHomeDispatchGuideItem> dispatchGuides)?  $default,) {final _that = this;
switch (_that) {
case _TenvioHomeDriverItem() when $default != null:
return $default(_that.warehouseId,_that.warehouse,_that.dispatchGuides);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioHomeDriverItem extends TenvioHomeDriverItem {
  const _TenvioHomeDriverItem({this.warehouseId, @JsonKey(fromJson: _tenvioWarehouseFromJson) this.warehouse, this.dispatchGuides = const []}): super._();
  factory _TenvioHomeDriverItem.fromJson(Map<String, dynamic> json) => _$TenvioHomeDriverItemFromJson(json);

/// [warehouseId] is the identifier of the warehouse.
@override final  String? warehouseId;
/// [warehouse] is the warehouse.
@override@JsonKey(fromJson: _tenvioWarehouseFromJson) final  Asset? warehouse;
/// [dispatchGuides] is the summary of the dispatch guides in the warehouse.
@override@JsonKey() final  List<TenvioHomeDispatchGuideItem> dispatchGuides;

/// Create a copy of TenvioHomeDriverItem
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioHomeDriverItemCopyWith<_TenvioHomeDriverItem> get copyWith => __$TenvioHomeDriverItemCopyWithImpl<_TenvioHomeDriverItem>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioHomeDriverItemToJson(this, );
}

@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is _TenvioHomeDriverItem&&(identical(other.warehouseId, warehouseId) || other.warehouseId == warehouseId)&&(identical(other.warehouse, warehouse) || other.warehouse == warehouse)&&const DeepCollectionEquality().equals(other.dispatchGuides, dispatchGuides));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,warehouseId,warehouse,const DeepCollectionEquality().hash(dispatchGuides));

@override
String toString() {
  return 'TenvioHomeDriverItem(warehouseId: $warehouseId, warehouse: $warehouse, dispatchGuides: $dispatchGuides)';
}


}

/// @nodoc
abstract mixin class _$TenvioHomeDriverItemCopyWith<$Res> implements $TenvioHomeDriverItemCopyWith<$Res> {
  factory _$TenvioHomeDriverItemCopyWith(_TenvioHomeDriverItem value, $Res Function(_TenvioHomeDriverItem) _then) = __$TenvioHomeDriverItemCopyWithImpl;
@override @useResult
$Res call({
 String? warehouseId,@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? warehouse, List<TenvioHomeDispatchGuideItem> dispatchGuides
});


@override $AssetCopyWith<$Res>? get warehouse;

}
/// @nodoc
class __$TenvioHomeDriverItemCopyWithImpl<$Res>
    implements _$TenvioHomeDriverItemCopyWith<$Res> {
  __$TenvioHomeDriverItemCopyWithImpl(this._self, this._then);

  final _TenvioHomeDriverItem _self;
  final $Res Function(_TenvioHomeDriverItem) _then;

/// Create a copy of TenvioHomeDriverItem
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? warehouseId = freezed,Object? warehouse = freezed,Object? dispatchGuides = null,}) {
  return _then(_TenvioHomeDriverItem(
warehouseId: freezed == warehouseId ? _self.warehouseId : warehouseId // ignore: cast_nullable_to_non_nullable
as String?,warehouse: freezed == warehouse ? _self.warehouse : warehouse // ignore: cast_nullable_to_non_nullable
as Asset?,dispatchGuides: null == dispatchGuides ? _self.dispatchGuides : dispatchGuides // ignore: cast_nullable_to_non_nullable
as List<TenvioHomeDispatchGuideItem>,
  ));
}

/// Create a copy of TenvioHomeDriverItem
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$AssetCopyWith<$Res>? get warehouse {
    if (_self.warehouse == null) {
    return null;
  }

  return $AssetCopyWith<$Res>(_self.warehouse!, (value) {
    return _then(_self.copyWith(warehouse: value));
  });
}
}


/// @nodoc
mixin _$TenvioHomeDispatchGuideItem {

/// [containsHighPriority] indicates if the dispatch guide has high priority packages.
 bool get containsHighPriority;/// [packagesCount] is the number of packages to deliver.
 int? get packagesCount;/// [destinationsCount] is the number of destinations.
 int? get destinationsCount;/// [updatedAt] is the date and time of the last update.
@TimestampOrNullConverter() DateTime? get updatedAt;/// [dispatchGuideId] is the identifier of the dispatch guide.
 String? get dispatchGuideId;
/// Create a copy of TenvioHomeDispatchGuideItem
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioHomeDispatchGuideItemCopyWith<TenvioHomeDispatchGuideItem> get copyWith => _$TenvioHomeDispatchGuideItemCopyWithImpl<TenvioHomeDispatchGuideItem>(this as TenvioHomeDispatchGuideItem, _$identity);

  /// Serializes this TenvioHomeDispatchGuideItem to a JSON map.
  Map<String, dynamic> toJson();


@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is TenvioHomeDispatchGuideItem&&(identical(other.containsHighPriority, containsHighPriority) || other.containsHighPriority == containsHighPriority)&&(identical(other.packagesCount, packagesCount) || other.packagesCount == packagesCount)&&(identical(other.destinationsCount, destinationsCount) || other.destinationsCount == destinationsCount)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt)&&(identical(other.dispatchGuideId, dispatchGuideId) || other.dispatchGuideId == dispatchGuideId));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,containsHighPriority,packagesCount,destinationsCount,updatedAt,dispatchGuideId);

@override
String toString() {
  return 'TenvioHomeDispatchGuideItem(containsHighPriority: $containsHighPriority, packagesCount: $packagesCount, destinationsCount: $destinationsCount, updatedAt: $updatedAt, dispatchGuideId: $dispatchGuideId)';
}


}

/// @nodoc
abstract mixin class $TenvioHomeDispatchGuideItemCopyWith<$Res>  {
  factory $TenvioHomeDispatchGuideItemCopyWith(TenvioHomeDispatchGuideItem value, $Res Function(TenvioHomeDispatchGuideItem) _then) = _$TenvioHomeDispatchGuideItemCopyWithImpl;
@useResult
$Res call({
 bool containsHighPriority, int? packagesCount, int? destinationsCount,@TimestampOrNullConverter() DateTime? updatedAt, String? dispatchGuideId
});




}
/// @nodoc
class _$TenvioHomeDispatchGuideItemCopyWithImpl<$Res>
    implements $TenvioHomeDispatchGuideItemCopyWith<$Res> {
  _$TenvioHomeDispatchGuideItemCopyWithImpl(this._self, this._then);

  final TenvioHomeDispatchGuideItem _self;
  final $Res Function(TenvioHomeDispatchGuideItem) _then;

/// Create a copy of TenvioHomeDispatchGuideItem
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? containsHighPriority = null,Object? packagesCount = freezed,Object? destinationsCount = freezed,Object? updatedAt = freezed,Object? dispatchGuideId = freezed,}) {
  return _then(_self.copyWith(
containsHighPriority: null == containsHighPriority ? _self.containsHighPriority : containsHighPriority // ignore: cast_nullable_to_non_nullable
as bool,packagesCount: freezed == packagesCount ? _self.packagesCount : packagesCount // ignore: cast_nullable_to_non_nullable
as int?,destinationsCount: freezed == destinationsCount ? _self.destinationsCount : destinationsCount // ignore: cast_nullable_to_non_nullable
as int?,updatedAt: freezed == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime?,dispatchGuideId: freezed == dispatchGuideId ? _self.dispatchGuideId : dispatchGuideId // ignore: cast_nullable_to_non_nullable
as String?,
  ));
}

}


/// Adds pattern-matching-related methods to [TenvioHomeDispatchGuideItem].
extension TenvioHomeDispatchGuideItemPatterns on TenvioHomeDispatchGuideItem {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioHomeDispatchGuideItem value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioHomeDispatchGuideItem() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioHomeDispatchGuideItem value)  $default,){
final _that = this;
switch (_that) {
case _TenvioHomeDispatchGuideItem():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioHomeDispatchGuideItem value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioHomeDispatchGuideItem() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( bool containsHighPriority,  int? packagesCount,  int? destinationsCount, @TimestampOrNullConverter()  DateTime? updatedAt,  String? dispatchGuideId)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioHomeDispatchGuideItem() when $default != null:
return $default(_that.containsHighPriority,_that.packagesCount,_that.destinationsCount,_that.updatedAt,_that.dispatchGuideId);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( bool containsHighPriority,  int? packagesCount,  int? destinationsCount, @TimestampOrNullConverter()  DateTime? updatedAt,  String? dispatchGuideId)  $default,) {final _that = this;
switch (_that) {
case _TenvioHomeDispatchGuideItem():
return $default(_that.containsHighPriority,_that.packagesCount,_that.destinationsCount,_that.updatedAt,_that.dispatchGuideId);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( bool containsHighPriority,  int? packagesCount,  int? destinationsCount, @TimestampOrNullConverter()  DateTime? updatedAt,  String? dispatchGuideId)?  $default,) {final _that = this;
switch (_that) {
case _TenvioHomeDispatchGuideItem() when $default != null:
return $default(_that.containsHighPriority,_that.packagesCount,_that.destinationsCount,_that.updatedAt,_that.dispatchGuideId);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioHomeDispatchGuideItem extends TenvioHomeDispatchGuideItem {
  const _TenvioHomeDispatchGuideItem({this.containsHighPriority = false, this.packagesCount, this.destinationsCount, @TimestampOrNullConverter() this.updatedAt, this.dispatchGuideId}): super._();
  factory _TenvioHomeDispatchGuideItem.fromJson(Map<String, dynamic> json) => _$TenvioHomeDispatchGuideItemFromJson(json);

/// [containsHighPriority] indicates if the dispatch guide has high priority packages.
@override@JsonKey() final  bool containsHighPriority;
/// [packagesCount] is the number of packages to deliver.
@override final  int? packagesCount;
/// [destinationsCount] is the number of destinations.
@override final  int? destinationsCount;
/// [updatedAt] is the date and time of the last update.
@override@TimestampOrNullConverter() final  DateTime? updatedAt;
/// [dispatchGuideId] is the identifier of the dispatch guide.
@override final  String? dispatchGuideId;

/// Create a copy of TenvioHomeDispatchGuideItem
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioHomeDispatchGuideItemCopyWith<_TenvioHomeDispatchGuideItem> get copyWith => __$TenvioHomeDispatchGuideItemCopyWithImpl<_TenvioHomeDispatchGuideItem>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioHomeDispatchGuideItemToJson(this, );
}

@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is _TenvioHomeDispatchGuideItem&&(identical(other.containsHighPriority, containsHighPriority) || other.containsHighPriority == containsHighPriority)&&(identical(other.packagesCount, packagesCount) || other.packagesCount == packagesCount)&&(identical(other.destinationsCount, destinationsCount) || other.destinationsCount == destinationsCount)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt)&&(identical(other.dispatchGuideId, dispatchGuideId) || other.dispatchGuideId == dispatchGuideId));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,containsHighPriority,packagesCount,destinationsCount,updatedAt,dispatchGuideId);

@override
String toString() {
  return 'TenvioHomeDispatchGuideItem(containsHighPriority: $containsHighPriority, packagesCount: $packagesCount, destinationsCount: $destinationsCount, updatedAt: $updatedAt, dispatchGuideId: $dispatchGuideId)';
}


}

/// @nodoc
abstract mixin class _$TenvioHomeDispatchGuideItemCopyWith<$Res> implements $TenvioHomeDispatchGuideItemCopyWith<$Res> {
  factory _$TenvioHomeDispatchGuideItemCopyWith(_TenvioHomeDispatchGuideItem value, $Res Function(_TenvioHomeDispatchGuideItem) _then) = __$TenvioHomeDispatchGuideItemCopyWithImpl;
@override @useResult
$Res call({
 bool containsHighPriority, int? packagesCount, int? destinationsCount,@TimestampOrNullConverter() DateTime? updatedAt, String? dispatchGuideId
});




}
/// @nodoc
class __$TenvioHomeDispatchGuideItemCopyWithImpl<$Res>
    implements _$TenvioHomeDispatchGuideItemCopyWith<$Res> {
  __$TenvioHomeDispatchGuideItemCopyWithImpl(this._self, this._then);

  final _TenvioHomeDispatchGuideItem _self;
  final $Res Function(_TenvioHomeDispatchGuideItem) _then;

/// Create a copy of TenvioHomeDispatchGuideItem
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? containsHighPriority = null,Object? packagesCount = freezed,Object? destinationsCount = freezed,Object? updatedAt = freezed,Object? dispatchGuideId = freezed,}) {
  return _then(_TenvioHomeDispatchGuideItem(
containsHighPriority: null == containsHighPriority ? _self.containsHighPriority : containsHighPriority // ignore: cast_nullable_to_non_nullable
as bool,packagesCount: freezed == packagesCount ? _self.packagesCount : packagesCount // ignore: cast_nullable_to_non_nullable
as int?,destinationsCount: freezed == destinationsCount ? _self.destinationsCount : destinationsCount // ignore: cast_nullable_to_non_nullable
as int?,updatedAt: freezed == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime?,dispatchGuideId: freezed == dispatchGuideId ? _self.dispatchGuideId : dispatchGuideId // ignore: cast_nullable_to_non_nullable
as String?,
  ));
}


}


/// @nodoc
mixin _$TenvioItem {

/// [id] is the unique identifier of the item.
 String get id;/// [matrixId] is the identifier of the matrix item of this item.
 String? get matrixId;/// [matrix] is the matrix item of this item.
 TenvioMatrixItem? get matrix;/// [location] is the location of the item.
@JsonKey(unknownEnumValue: TenvioItemLocation.unknown) TenvioItemLocation? get location;/// [status] is the status of the item.
@JsonKey(fromJson: _tenvioItemStatusFromJson) TenvioItemStatus? get status;/// [address] is the address of the item. Only available when the item is at the customer.
 String? get address;/// [pickupDate] is the date when the item was picked up by the carrier. Only available when the item is at the
/// customer.
@TimestampOrNullConverter() DateTime? get pickupDate;/// [customProperties] are the values of the custom properties of the item, the key is the name of the property.
@DynamicMapConverterNullable() Map<String, dynamic>? get customProperties;/// [warehouse] is the warehouse where the item is located. Only available when the item is in the warehouse.
@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? get warehouse;/// [warehouseId] is the identifier of the warehouse where the item is located.
 String? get warehouseId;/// [packageId] is the identifier of the package where the item is included.
 String? get packageId;/// [package] is the package where the item is included.
 TenvioPackage? get package;/// [orderId] is the identifier of the order where the item is included.
 String? get orderId;/// [order] is the order where the item is included.
 TenvioOrder? get order;/// [createdAt] is the date when the item was created.
@TimestampOrNullConverter() DateTime? get createdAt;/// [updatedAt] is the date when the item was updated.
@TimestampOrNullConverter() DateTime? get updatedAt;
/// Create a copy of TenvioItem
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioItemCopyWith<TenvioItem> get copyWith => _$TenvioItemCopyWithImpl<TenvioItem>(this as TenvioItem, _$identity);

  /// Serializes this TenvioItem to a JSON map.
  Map<String, dynamic> toJson();


@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is TenvioItem&&(identical(other.id, id) || other.id == id)&&(identical(other.matrixId, matrixId) || other.matrixId == matrixId)&&(identical(other.matrix, matrix) || other.matrix == matrix)&&(identical(other.location, location) || other.location == location)&&(identical(other.status, status) || other.status == status)&&(identical(other.address, address) || other.address == address)&&(identical(other.pickupDate, pickupDate) || other.pickupDate == pickupDate)&&const DeepCollectionEquality().equals(other.customProperties, customProperties)&&(identical(other.warehouse, warehouse) || other.warehouse == warehouse)&&(identical(other.warehouseId, warehouseId) || other.warehouseId == warehouseId)&&(identical(other.packageId, packageId) || other.packageId == packageId)&&(identical(other.package, package) || other.package == package)&&(identical(other.orderId, orderId) || other.orderId == orderId)&&(identical(other.order, order) || other.order == order)&&(identical(other.createdAt, createdAt) || other.createdAt == createdAt)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,id,matrixId,matrix,location,status,address,pickupDate,const DeepCollectionEquality().hash(customProperties),warehouse,warehouseId,packageId,package,orderId,order,createdAt,updatedAt);

@override
String toString() {
  return 'TenvioItem(id: $id, matrixId: $matrixId, matrix: $matrix, location: $location, status: $status, address: $address, pickupDate: $pickupDate, customProperties: $customProperties, warehouse: $warehouse, warehouseId: $warehouseId, packageId: $packageId, package: $package, orderId: $orderId, order: $order, createdAt: $createdAt, updatedAt: $updatedAt)';
}


}

/// @nodoc
abstract mixin class $TenvioItemCopyWith<$Res>  {
  factory $TenvioItemCopyWith(TenvioItem value, $Res Function(TenvioItem) _then) = _$TenvioItemCopyWithImpl;
@useResult
$Res call({
 String id, String? matrixId, TenvioMatrixItem? matrix,@JsonKey(unknownEnumValue: TenvioItemLocation.unknown) TenvioItemLocation? location,@JsonKey(fromJson: _tenvioItemStatusFromJson) TenvioItemStatus? status, String? address,@TimestampOrNullConverter() DateTime? pickupDate,@DynamicMapConverterNullable() Map<String, dynamic>? customProperties,@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? warehouse, String? warehouseId, String? packageId, TenvioPackage? package, String? orderId, TenvioOrder? order,@TimestampOrNullConverter() DateTime? createdAt,@TimestampOrNullConverter() DateTime? updatedAt
});


$TenvioMatrixItemCopyWith<$Res>? get matrix;$AssetCopyWith<$Res>? get warehouse;$TenvioPackageCopyWith<$Res>? get package;$TenvioOrderCopyWith<$Res>? get order;

}
/// @nodoc
class _$TenvioItemCopyWithImpl<$Res>
    implements $TenvioItemCopyWith<$Res> {
  _$TenvioItemCopyWithImpl(this._self, this._then);

  final TenvioItem _self;
  final $Res Function(TenvioItem) _then;

/// Create a copy of TenvioItem
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? id = null,Object? matrixId = freezed,Object? matrix = freezed,Object? location = freezed,Object? status = freezed,Object? address = freezed,Object? pickupDate = freezed,Object? customProperties = freezed,Object? warehouse = freezed,Object? warehouseId = freezed,Object? packageId = freezed,Object? package = freezed,Object? orderId = freezed,Object? order = freezed,Object? createdAt = freezed,Object? updatedAt = freezed,}) {
  return _then(_self.copyWith(
id: null == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String,matrixId: freezed == matrixId ? _self.matrixId : matrixId // ignore: cast_nullable_to_non_nullable
as String?,matrix: freezed == matrix ? _self.matrix : matrix // ignore: cast_nullable_to_non_nullable
as TenvioMatrixItem?,location: freezed == location ? _self.location : location // ignore: cast_nullable_to_non_nullable
as TenvioItemLocation?,status: freezed == status ? _self.status : status // ignore: cast_nullable_to_non_nullable
as TenvioItemStatus?,address: freezed == address ? _self.address : address // ignore: cast_nullable_to_non_nullable
as String?,pickupDate: freezed == pickupDate ? _self.pickupDate : pickupDate // ignore: cast_nullable_to_non_nullable
as DateTime?,customProperties: freezed == customProperties ? _self.customProperties : customProperties // ignore: cast_nullable_to_non_nullable
as Map<String, dynamic>?,warehouse: freezed == warehouse ? _self.warehouse : warehouse // ignore: cast_nullable_to_non_nullable
as Asset?,warehouseId: freezed == warehouseId ? _self.warehouseId : warehouseId // ignore: cast_nullable_to_non_nullable
as String?,packageId: freezed == packageId ? _self.packageId : packageId // ignore: cast_nullable_to_non_nullable
as String?,package: freezed == package ? _self.package : package // ignore: cast_nullable_to_non_nullable
as TenvioPackage?,orderId: freezed == orderId ? _self.orderId : orderId // ignore: cast_nullable_to_non_nullable
as String?,order: freezed == order ? _self.order : order // ignore: cast_nullable_to_non_nullable
as TenvioOrder?,createdAt: freezed == createdAt ? _self.createdAt : createdAt // ignore: cast_nullable_to_non_nullable
as DateTime?,updatedAt: freezed == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime?,
  ));
}
/// Create a copy of TenvioItem
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioMatrixItemCopyWith<$Res>? get matrix {
    if (_self.matrix == null) {
    return null;
  }

  return $TenvioMatrixItemCopyWith<$Res>(_self.matrix!, (value) {
    return _then(_self.copyWith(matrix: value));
  });
}/// Create a copy of TenvioItem
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$AssetCopyWith<$Res>? get warehouse {
    if (_self.warehouse == null) {
    return null;
  }

  return $AssetCopyWith<$Res>(_self.warehouse!, (value) {
    return _then(_self.copyWith(warehouse: value));
  });
}/// Create a copy of TenvioItem
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioPackageCopyWith<$Res>? get package {
    if (_self.package == null) {
    return null;
  }

  return $TenvioPackageCopyWith<$Res>(_self.package!, (value) {
    return _then(_self.copyWith(package: value));
  });
}/// Create a copy of TenvioItem
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioOrderCopyWith<$Res>? get order {
    if (_self.order == null) {
    return null;
  }

  return $TenvioOrderCopyWith<$Res>(_self.order!, (value) {
    return _then(_self.copyWith(order: value));
  });
}
}


/// Adds pattern-matching-related methods to [TenvioItem].
extension TenvioItemPatterns on TenvioItem {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioItem value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioItem() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioItem value)  $default,){
final _that = this;
switch (_that) {
case _TenvioItem():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioItem value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioItem() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String id,  String? matrixId,  TenvioMatrixItem? matrix, @JsonKey(unknownEnumValue: TenvioItemLocation.unknown)  TenvioItemLocation? location, @JsonKey(fromJson: _tenvioItemStatusFromJson)  TenvioItemStatus? status,  String? address, @TimestampOrNullConverter()  DateTime? pickupDate, @DynamicMapConverterNullable()  Map<String, dynamic>? customProperties, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? warehouse,  String? warehouseId,  String? packageId,  TenvioPackage? package,  String? orderId,  TenvioOrder? order, @TimestampOrNullConverter()  DateTime? createdAt, @TimestampOrNullConverter()  DateTime? updatedAt)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioItem() when $default != null:
return $default(_that.id,_that.matrixId,_that.matrix,_that.location,_that.status,_that.address,_that.pickupDate,_that.customProperties,_that.warehouse,_that.warehouseId,_that.packageId,_that.package,_that.orderId,_that.order,_that.createdAt,_that.updatedAt);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String id,  String? matrixId,  TenvioMatrixItem? matrix, @JsonKey(unknownEnumValue: TenvioItemLocation.unknown)  TenvioItemLocation? location, @JsonKey(fromJson: _tenvioItemStatusFromJson)  TenvioItemStatus? status,  String? address, @TimestampOrNullConverter()  DateTime? pickupDate, @DynamicMapConverterNullable()  Map<String, dynamic>? customProperties, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? warehouse,  String? warehouseId,  String? packageId,  TenvioPackage? package,  String? orderId,  TenvioOrder? order, @TimestampOrNullConverter()  DateTime? createdAt, @TimestampOrNullConverter()  DateTime? updatedAt)  $default,) {final _that = this;
switch (_that) {
case _TenvioItem():
return $default(_that.id,_that.matrixId,_that.matrix,_that.location,_that.status,_that.address,_that.pickupDate,_that.customProperties,_that.warehouse,_that.warehouseId,_that.packageId,_that.package,_that.orderId,_that.order,_that.createdAt,_that.updatedAt);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String id,  String? matrixId,  TenvioMatrixItem? matrix, @JsonKey(unknownEnumValue: TenvioItemLocation.unknown)  TenvioItemLocation? location, @JsonKey(fromJson: _tenvioItemStatusFromJson)  TenvioItemStatus? status,  String? address, @TimestampOrNullConverter()  DateTime? pickupDate, @DynamicMapConverterNullable()  Map<String, dynamic>? customProperties, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? warehouse,  String? warehouseId,  String? packageId,  TenvioPackage? package,  String? orderId,  TenvioOrder? order, @TimestampOrNullConverter()  DateTime? createdAt, @TimestampOrNullConverter()  DateTime? updatedAt)?  $default,) {final _that = this;
switch (_that) {
case _TenvioItem() when $default != null:
return $default(_that.id,_that.matrixId,_that.matrix,_that.location,_that.status,_that.address,_that.pickupDate,_that.customProperties,_that.warehouse,_that.warehouseId,_that.packageId,_that.package,_that.orderId,_that.order,_that.createdAt,_that.updatedAt);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioItem extends TenvioItem {
  const _TenvioItem({required this.id, this.matrixId, this.matrix, @JsonKey(unknownEnumValue: TenvioItemLocation.unknown) this.location, @JsonKey(fromJson: _tenvioItemStatusFromJson) this.status, this.address, @TimestampOrNullConverter() this.pickupDate, @DynamicMapConverterNullable() this.customProperties, @JsonKey(fromJson: _tenvioWarehouseFromJson) this.warehouse, this.warehouseId, this.packageId, this.package, this.orderId, this.order, @TimestampOrNullConverter() this.createdAt, @TimestampOrNullConverter() this.updatedAt}): super._();
  factory _TenvioItem.fromJson(Map<String, dynamic> json) => _$TenvioItemFromJson(json);

/// [id] is the unique identifier of the item.
@override final  String id;
/// [matrixId] is the identifier of the matrix item of this item.
@override final  String? matrixId;
/// [matrix] is the matrix item of this item.
@override final  TenvioMatrixItem? matrix;
/// [location] is the location of the item.
@override@JsonKey(unknownEnumValue: TenvioItemLocation.unknown) final  TenvioItemLocation? location;
/// [status] is the status of the item.
@override@JsonKey(fromJson: _tenvioItemStatusFromJson) final  TenvioItemStatus? status;
/// [address] is the address of the item. Only available when the item is at the customer.
@override final  String? address;
/// [pickupDate] is the date when the item was picked up by the carrier. Only available when the item is at the
/// customer.
@override@TimestampOrNullConverter() final  DateTime? pickupDate;
/// [customProperties] are the values of the custom properties of the item, the key is the name of the property.
@override@DynamicMapConverterNullable() final  Map<String, dynamic>? customProperties;
/// [warehouse] is the warehouse where the item is located. Only available when the item is in the warehouse.
@override@JsonKey(fromJson: _tenvioWarehouseFromJson) final  Asset? warehouse;
/// [warehouseId] is the identifier of the warehouse where the item is located.
@override final  String? warehouseId;
/// [packageId] is the identifier of the package where the item is included.
@override final  String? packageId;
/// [package] is the package where the item is included.
@override final  TenvioPackage? package;
/// [orderId] is the identifier of the order where the item is included.
@override final  String? orderId;
/// [order] is the order where the item is included.
@override final  TenvioOrder? order;
/// [createdAt] is the date when the item was created.
@override@TimestampOrNullConverter() final  DateTime? createdAt;
/// [updatedAt] is the date when the item was updated.
@override@TimestampOrNullConverter() final  DateTime? updatedAt;

/// Create a copy of TenvioItem
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioItemCopyWith<_TenvioItem> get copyWith => __$TenvioItemCopyWithImpl<_TenvioItem>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioItemToJson(this, );
}

@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is _TenvioItem&&(identical(other.id, id) || other.id == id)&&(identical(other.matrixId, matrixId) || other.matrixId == matrixId)&&(identical(other.matrix, matrix) || other.matrix == matrix)&&(identical(other.location, location) || other.location == location)&&(identical(other.status, status) || other.status == status)&&(identical(other.address, address) || other.address == address)&&(identical(other.pickupDate, pickupDate) || other.pickupDate == pickupDate)&&const DeepCollectionEquality().equals(other.customProperties, customProperties)&&(identical(other.warehouse, warehouse) || other.warehouse == warehouse)&&(identical(other.warehouseId, warehouseId) || other.warehouseId == warehouseId)&&(identical(other.packageId, packageId) || other.packageId == packageId)&&(identical(other.package, package) || other.package == package)&&(identical(other.orderId, orderId) || other.orderId == orderId)&&(identical(other.order, order) || other.order == order)&&(identical(other.createdAt, createdAt) || other.createdAt == createdAt)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,id,matrixId,matrix,location,status,address,pickupDate,const DeepCollectionEquality().hash(customProperties),warehouse,warehouseId,packageId,package,orderId,order,createdAt,updatedAt);

@override
String toString() {
  return 'TenvioItem(id: $id, matrixId: $matrixId, matrix: $matrix, location: $location, status: $status, address: $address, pickupDate: $pickupDate, customProperties: $customProperties, warehouse: $warehouse, warehouseId: $warehouseId, packageId: $packageId, package: $package, orderId: $orderId, order: $order, createdAt: $createdAt, updatedAt: $updatedAt)';
}


}

/// @nodoc
abstract mixin class _$TenvioItemCopyWith<$Res> implements $TenvioItemCopyWith<$Res> {
  factory _$TenvioItemCopyWith(_TenvioItem value, $Res Function(_TenvioItem) _then) = __$TenvioItemCopyWithImpl;
@override @useResult
$Res call({
 String id, String? matrixId, TenvioMatrixItem? matrix,@JsonKey(unknownEnumValue: TenvioItemLocation.unknown) TenvioItemLocation? location,@JsonKey(fromJson: _tenvioItemStatusFromJson) TenvioItemStatus? status, String? address,@TimestampOrNullConverter() DateTime? pickupDate,@DynamicMapConverterNullable() Map<String, dynamic>? customProperties,@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? warehouse, String? warehouseId, String? packageId, TenvioPackage? package, String? orderId, TenvioOrder? order,@TimestampOrNullConverter() DateTime? createdAt,@TimestampOrNullConverter() DateTime? updatedAt
});


@override $TenvioMatrixItemCopyWith<$Res>? get matrix;@override $AssetCopyWith<$Res>? get warehouse;@override $TenvioPackageCopyWith<$Res>? get package;@override $TenvioOrderCopyWith<$Res>? get order;

}
/// @nodoc
class __$TenvioItemCopyWithImpl<$Res>
    implements _$TenvioItemCopyWith<$Res> {
  __$TenvioItemCopyWithImpl(this._self, this._then);

  final _TenvioItem _self;
  final $Res Function(_TenvioItem) _then;

/// Create a copy of TenvioItem
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? id = null,Object? matrixId = freezed,Object? matrix = freezed,Object? location = freezed,Object? status = freezed,Object? address = freezed,Object? pickupDate = freezed,Object? customProperties = freezed,Object? warehouse = freezed,Object? warehouseId = freezed,Object? packageId = freezed,Object? package = freezed,Object? orderId = freezed,Object? order = freezed,Object? createdAt = freezed,Object? updatedAt = freezed,}) {
  return _then(_TenvioItem(
id: null == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String,matrixId: freezed == matrixId ? _self.matrixId : matrixId // ignore: cast_nullable_to_non_nullable
as String?,matrix: freezed == matrix ? _self.matrix : matrix // ignore: cast_nullable_to_non_nullable
as TenvioMatrixItem?,location: freezed == location ? _self.location : location // ignore: cast_nullable_to_non_nullable
as TenvioItemLocation?,status: freezed == status ? _self.status : status // ignore: cast_nullable_to_non_nullable
as TenvioItemStatus?,address: freezed == address ? _self.address : address // ignore: cast_nullable_to_non_nullable
as String?,pickupDate: freezed == pickupDate ? _self.pickupDate : pickupDate // ignore: cast_nullable_to_non_nullable
as DateTime?,customProperties: freezed == customProperties ? _self.customProperties : customProperties // ignore: cast_nullable_to_non_nullable
as Map<String, dynamic>?,warehouse: freezed == warehouse ? _self.warehouse : warehouse // ignore: cast_nullable_to_non_nullable
as Asset?,warehouseId: freezed == warehouseId ? _self.warehouseId : warehouseId // ignore: cast_nullable_to_non_nullable
as String?,packageId: freezed == packageId ? _self.packageId : packageId // ignore: cast_nullable_to_non_nullable
as String?,package: freezed == package ? _self.package : package // ignore: cast_nullable_to_non_nullable
as TenvioPackage?,orderId: freezed == orderId ? _self.orderId : orderId // ignore: cast_nullable_to_non_nullable
as String?,order: freezed == order ? _self.order : order // ignore: cast_nullable_to_non_nullable
as TenvioOrder?,createdAt: freezed == createdAt ? _self.createdAt : createdAt // ignore: cast_nullable_to_non_nullable
as DateTime?,updatedAt: freezed == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime?,
  ));
}

/// Create a copy of TenvioItem
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioMatrixItemCopyWith<$Res>? get matrix {
    if (_self.matrix == null) {
    return null;
  }

  return $TenvioMatrixItemCopyWith<$Res>(_self.matrix!, (value) {
    return _then(_self.copyWith(matrix: value));
  });
}/// Create a copy of TenvioItem
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$AssetCopyWith<$Res>? get warehouse {
    if (_self.warehouse == null) {
    return null;
  }

  return $AssetCopyWith<$Res>(_self.warehouse!, (value) {
    return _then(_self.copyWith(warehouse: value));
  });
}/// Create a copy of TenvioItem
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioPackageCopyWith<$Res>? get package {
    if (_self.package == null) {
    return null;
  }

  return $TenvioPackageCopyWith<$Res>(_self.package!, (value) {
    return _then(_self.copyWith(package: value));
  });
}/// Create a copy of TenvioItem
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioOrderCopyWith<$Res>? get order {
    if (_self.order == null) {
    return null;
  }

  return $TenvioOrderCopyWith<$Res>(_self.order!, (value) {
    return _then(_self.copyWith(order: value));
  });
}
}


/// @nodoc
mixin _$TenvioItemInput {

/// [id] is the unique identifier of the item, or `null` when creating a new one.
 String? get id;/// [id] is the unique identifier of the item, or `null` when creating a new one.
 set id(String? value);/// [matrixId] is the identifier of the matrix item of the item. The backend requires it.
 String? get matrixId;/// [matrixId] is the identifier of the matrix item of the item. The backend requires it.
 set matrixId(String? value);/// [location] is the location of the item. Defaults to [TenvioItemLocation.inWarehouse].
@JsonKey(unknownEnumValue: TenvioItemLocation.unknown, includeIfNull: false, toJson: _tenvioItemLocationToWire) TenvioItemLocation get location;/// [location] is the location of the item. Defaults to [TenvioItemLocation.inWarehouse].
@JsonKey(unknownEnumValue: TenvioItemLocation.unknown, includeIfNull: false, toJson: _tenvioItemLocationToWire) set location(TenvioItemLocation value);/// [address] is the address of the item. Only used when the item is at the customer.
 String? get address;/// [address] is the address of the item. Only used when the item is at the customer.
 set address(String? value);/// [pickupDate] is the date when the item was picked up by the carrier.
@TimestampOrNullConverter() DateTime? get pickupDate;/// [pickupDate] is the date when the item was picked up by the carrier.
@TimestampOrNullConverter() set pickupDate(DateTime? value);/// [customProperties] are the values of the custom properties of the item. Defaults to an empty map.
@DynamicMapConverter() Map<String, dynamic> get customProperties;/// [customProperties] are the values of the custom properties of the item. Defaults to an empty map.
@DynamicMapConverter() set customProperties(Map<String, dynamic> value);/// [warehouseId] is the identifier of the warehouse where the item is stored.
 String? get warehouseId;/// [warehouseId] is the identifier of the warehouse where the item is stored.
 set warehouseId(String? value);
/// Create a copy of TenvioItemInput
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioItemInputCopyWith<TenvioItemInput> get copyWith => _$TenvioItemInputCopyWithImpl<TenvioItemInput>(this as TenvioItemInput, _$identity);

  /// Serializes this TenvioItemInput to a JSON map.
  Map<String, dynamic> toJson();




@override
String toString() {
  return 'TenvioItemInput(id: $id, matrixId: $matrixId, location: $location, address: $address, pickupDate: $pickupDate, customProperties: $customProperties, warehouseId: $warehouseId)';
}


}

/// @nodoc
abstract mixin class $TenvioItemInputCopyWith<$Res>  {
  factory $TenvioItemInputCopyWith(TenvioItemInput value, $Res Function(TenvioItemInput) _then) = _$TenvioItemInputCopyWithImpl;
@useResult
$Res call({
 String? id, String? matrixId,@JsonKey(unknownEnumValue: TenvioItemLocation.unknown, includeIfNull: false, toJson: _tenvioItemLocationToWire) TenvioItemLocation location, String? address,@TimestampOrNullConverter() DateTime? pickupDate,@DynamicMapConverter() Map<String, dynamic> customProperties, String? warehouseId
});




}
/// @nodoc
class _$TenvioItemInputCopyWithImpl<$Res>
    implements $TenvioItemInputCopyWith<$Res> {
  _$TenvioItemInputCopyWithImpl(this._self, this._then);

  final TenvioItemInput _self;
  final $Res Function(TenvioItemInput) _then;

/// Create a copy of TenvioItemInput
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? id = freezed,Object? matrixId = freezed,Object? location = null,Object? address = freezed,Object? pickupDate = freezed,Object? customProperties = null,Object? warehouseId = freezed,}) {
  return _then(_self.copyWith(
id: freezed == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String?,matrixId: freezed == matrixId ? _self.matrixId : matrixId // ignore: cast_nullable_to_non_nullable
as String?,location: null == location ? _self.location : location // ignore: cast_nullable_to_non_nullable
as TenvioItemLocation,address: freezed == address ? _self.address : address // ignore: cast_nullable_to_non_nullable
as String?,pickupDate: freezed == pickupDate ? _self.pickupDate : pickupDate // ignore: cast_nullable_to_non_nullable
as DateTime?,customProperties: null == customProperties ? _self.customProperties : customProperties // ignore: cast_nullable_to_non_nullable
as Map<String, dynamic>,warehouseId: freezed == warehouseId ? _self.warehouseId : warehouseId // ignore: cast_nullable_to_non_nullable
as String?,
  ));
}

}


/// Adds pattern-matching-related methods to [TenvioItemInput].
extension TenvioItemInputPatterns on TenvioItemInput {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioItemInput value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioItemInput() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioItemInput value)  $default,){
final _that = this;
switch (_that) {
case _TenvioItemInput():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioItemInput value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioItemInput() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String? id,  String? matrixId, @JsonKey(unknownEnumValue: TenvioItemLocation.unknown, includeIfNull: false, toJson: _tenvioItemLocationToWire)  TenvioItemLocation location,  String? address, @TimestampOrNullConverter()  DateTime? pickupDate, @DynamicMapConverter()  Map<String, dynamic> customProperties,  String? warehouseId)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioItemInput() when $default != null:
return $default(_that.id,_that.matrixId,_that.location,_that.address,_that.pickupDate,_that.customProperties,_that.warehouseId);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String? id,  String? matrixId, @JsonKey(unknownEnumValue: TenvioItemLocation.unknown, includeIfNull: false, toJson: _tenvioItemLocationToWire)  TenvioItemLocation location,  String? address, @TimestampOrNullConverter()  DateTime? pickupDate, @DynamicMapConverter()  Map<String, dynamic> customProperties,  String? warehouseId)  $default,) {final _that = this;
switch (_that) {
case _TenvioItemInput():
return $default(_that.id,_that.matrixId,_that.location,_that.address,_that.pickupDate,_that.customProperties,_that.warehouseId);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String? id,  String? matrixId, @JsonKey(unknownEnumValue: TenvioItemLocation.unknown, includeIfNull: false, toJson: _tenvioItemLocationToWire)  TenvioItemLocation location,  String? address, @TimestampOrNullConverter()  DateTime? pickupDate, @DynamicMapConverter()  Map<String, dynamic> customProperties,  String? warehouseId)?  $default,) {final _that = this;
switch (_that) {
case _TenvioItemInput() when $default != null:
return $default(_that.id,_that.matrixId,_that.location,_that.address,_that.pickupDate,_that.customProperties,_that.warehouseId);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioItemInput extends TenvioItemInput {
   _TenvioItemInput({this.id, this.matrixId, @JsonKey(unknownEnumValue: TenvioItemLocation.unknown, includeIfNull: false, toJson: _tenvioItemLocationToWire) this.location = TenvioItemLocation.inWarehouse, this.address, @TimestampOrNullConverter() this.pickupDate, @DynamicMapConverter() this.customProperties = const {}, this.warehouseId}): super._();
  factory _TenvioItemInput.fromJson(Map<String, dynamic> json) => _$TenvioItemInputFromJson(json);

/// [id] is the unique identifier of the item, or `null` when creating a new one.
@override  String? id;
/// [matrixId] is the identifier of the matrix item of the item. The backend requires it.
@override  String? matrixId;
/// [location] is the location of the item. Defaults to [TenvioItemLocation.inWarehouse].
@override@JsonKey(unknownEnumValue: TenvioItemLocation.unknown, includeIfNull: false, toJson: _tenvioItemLocationToWire)  TenvioItemLocation location;
/// [address] is the address of the item. Only used when the item is at the customer.
@override  String? address;
/// [pickupDate] is the date when the item was picked up by the carrier.
@override@TimestampOrNullConverter()  DateTime? pickupDate;
/// [customProperties] are the values of the custom properties of the item. Defaults to an empty map.
@override@JsonKey()@DynamicMapConverter()  Map<String, dynamic> customProperties;
/// [warehouseId] is the identifier of the warehouse where the item is stored.
@override  String? warehouseId;

/// Create a copy of TenvioItemInput
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioItemInputCopyWith<_TenvioItemInput> get copyWith => __$TenvioItemInputCopyWithImpl<_TenvioItemInput>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioItemInputToJson(this, );
}



@override
String toString() {
  return 'TenvioItemInput(id: $id, matrixId: $matrixId, location: $location, address: $address, pickupDate: $pickupDate, customProperties: $customProperties, warehouseId: $warehouseId)';
}


}

/// @nodoc
abstract mixin class _$TenvioItemInputCopyWith<$Res> implements $TenvioItemInputCopyWith<$Res> {
  factory _$TenvioItemInputCopyWith(_TenvioItemInput value, $Res Function(_TenvioItemInput) _then) = __$TenvioItemInputCopyWithImpl;
@override @useResult
$Res call({
 String? id, String? matrixId,@JsonKey(unknownEnumValue: TenvioItemLocation.unknown, includeIfNull: false, toJson: _tenvioItemLocationToWire) TenvioItemLocation location, String? address,@TimestampOrNullConverter() DateTime? pickupDate,@DynamicMapConverter() Map<String, dynamic> customProperties, String? warehouseId
});




}
/// @nodoc
class __$TenvioItemInputCopyWithImpl<$Res>
    implements _$TenvioItemInputCopyWith<$Res> {
  __$TenvioItemInputCopyWithImpl(this._self, this._then);

  final _TenvioItemInput _self;
  final $Res Function(_TenvioItemInput) _then;

/// Create a copy of TenvioItemInput
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? id = freezed,Object? matrixId = freezed,Object? location = null,Object? address = freezed,Object? pickupDate = freezed,Object? customProperties = null,Object? warehouseId = freezed,}) {
  return _then(_TenvioItemInput(
id: freezed == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String?,matrixId: freezed == matrixId ? _self.matrixId : matrixId // ignore: cast_nullable_to_non_nullable
as String?,location: null == location ? _self.location : location // ignore: cast_nullable_to_non_nullable
as TenvioItemLocation,address: freezed == address ? _self.address : address // ignore: cast_nullable_to_non_nullable
as String?,pickupDate: freezed == pickupDate ? _self.pickupDate : pickupDate // ignore: cast_nullable_to_non_nullable
as DateTime?,customProperties: null == customProperties ? _self.customProperties : customProperties // ignore: cast_nullable_to_non_nullable
as Map<String, dynamic>,warehouseId: freezed == warehouseId ? _self.warehouseId : warehouseId // ignore: cast_nullable_to_non_nullable
as String?,
  ));
}


}


/// @nodoc
mixin _$TenvioBulkInput {

/// [customProperties] are the values of the custom properties shared by every new item. Defaults to an empty map.
@DynamicMapConverter() Map<String, dynamic> get customProperties;/// [customProperties] are the values of the custom properties shared by every new item. Defaults to an empty map.
@DynamicMapConverter() set customProperties(Map<String, dynamic> value);/// [matrixId] is the identifier of the matrix item of the new items.
 String? get matrixId;/// [matrixId] is the identifier of the matrix item of the new items.
 set matrixId(String? value);/// [quantity] is the quantity of items to register.
 int? get quantity;/// [quantity] is the quantity of items to register.
 set quantity(int? value);/// [warehouseId] is the identifier of the warehouse where the new items are located.
 String? get warehouseId;/// [warehouseId] is the identifier of the warehouse where the new items are located.
 set warehouseId(String? value);
/// Create a copy of TenvioBulkInput
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioBulkInputCopyWith<TenvioBulkInput> get copyWith => _$TenvioBulkInputCopyWithImpl<TenvioBulkInput>(this as TenvioBulkInput, _$identity);

  /// Serializes this TenvioBulkInput to a JSON map.
  Map<String, dynamic> toJson();




@override
String toString() {
  return 'TenvioBulkInput(customProperties: $customProperties, matrixId: $matrixId, quantity: $quantity, warehouseId: $warehouseId)';
}


}

/// @nodoc
abstract mixin class $TenvioBulkInputCopyWith<$Res>  {
  factory $TenvioBulkInputCopyWith(TenvioBulkInput value, $Res Function(TenvioBulkInput) _then) = _$TenvioBulkInputCopyWithImpl;
@useResult
$Res call({
@DynamicMapConverter() Map<String, dynamic> customProperties, String? matrixId, int? quantity, String? warehouseId
});




}
/// @nodoc
class _$TenvioBulkInputCopyWithImpl<$Res>
    implements $TenvioBulkInputCopyWith<$Res> {
  _$TenvioBulkInputCopyWithImpl(this._self, this._then);

  final TenvioBulkInput _self;
  final $Res Function(TenvioBulkInput) _then;

/// Create a copy of TenvioBulkInput
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? customProperties = null,Object? matrixId = freezed,Object? quantity = freezed,Object? warehouseId = freezed,}) {
  return _then(_self.copyWith(
customProperties: null == customProperties ? _self.customProperties : customProperties // ignore: cast_nullable_to_non_nullable
as Map<String, dynamic>,matrixId: freezed == matrixId ? _self.matrixId : matrixId // ignore: cast_nullable_to_non_nullable
as String?,quantity: freezed == quantity ? _self.quantity : quantity // ignore: cast_nullable_to_non_nullable
as int?,warehouseId: freezed == warehouseId ? _self.warehouseId : warehouseId // ignore: cast_nullable_to_non_nullable
as String?,
  ));
}

}


/// Adds pattern-matching-related methods to [TenvioBulkInput].
extension TenvioBulkInputPatterns on TenvioBulkInput {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioBulkInput value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioBulkInput() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioBulkInput value)  $default,){
final _that = this;
switch (_that) {
case _TenvioBulkInput():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioBulkInput value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioBulkInput() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function(@DynamicMapConverter()  Map<String, dynamic> customProperties,  String? matrixId,  int? quantity,  String? warehouseId)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioBulkInput() when $default != null:
return $default(_that.customProperties,_that.matrixId,_that.quantity,_that.warehouseId);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function(@DynamicMapConverter()  Map<String, dynamic> customProperties,  String? matrixId,  int? quantity,  String? warehouseId)  $default,) {final _that = this;
switch (_that) {
case _TenvioBulkInput():
return $default(_that.customProperties,_that.matrixId,_that.quantity,_that.warehouseId);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function(@DynamicMapConverter()  Map<String, dynamic> customProperties,  String? matrixId,  int? quantity,  String? warehouseId)?  $default,) {final _that = this;
switch (_that) {
case _TenvioBulkInput() when $default != null:
return $default(_that.customProperties,_that.matrixId,_that.quantity,_that.warehouseId);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioBulkInput extends TenvioBulkInput {
   _TenvioBulkInput({@DynamicMapConverter() this.customProperties = const {}, this.matrixId, this.quantity, this.warehouseId}): super._();
  factory _TenvioBulkInput.fromJson(Map<String, dynamic> json) => _$TenvioBulkInputFromJson(json);

/// [customProperties] are the values of the custom properties shared by every new item. Defaults to an empty map.
@override@JsonKey()@DynamicMapConverter()  Map<String, dynamic> customProperties;
/// [matrixId] is the identifier of the matrix item of the new items.
@override  String? matrixId;
/// [quantity] is the quantity of items to register.
@override  int? quantity;
/// [warehouseId] is the identifier of the warehouse where the new items are located.
@override  String? warehouseId;

/// Create a copy of TenvioBulkInput
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioBulkInputCopyWith<_TenvioBulkInput> get copyWith => __$TenvioBulkInputCopyWithImpl<_TenvioBulkInput>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioBulkInputToJson(this, );
}



@override
String toString() {
  return 'TenvioBulkInput(customProperties: $customProperties, matrixId: $matrixId, quantity: $quantity, warehouseId: $warehouseId)';
}


}

/// @nodoc
abstract mixin class _$TenvioBulkInputCopyWith<$Res> implements $TenvioBulkInputCopyWith<$Res> {
  factory _$TenvioBulkInputCopyWith(_TenvioBulkInput value, $Res Function(_TenvioBulkInput) _then) = __$TenvioBulkInputCopyWithImpl;
@override @useResult
$Res call({
@DynamicMapConverter() Map<String, dynamic> customProperties, String? matrixId, int? quantity, String? warehouseId
});




}
/// @nodoc
class __$TenvioBulkInputCopyWithImpl<$Res>
    implements _$TenvioBulkInputCopyWith<$Res> {
  __$TenvioBulkInputCopyWithImpl(this._self, this._then);

  final _TenvioBulkInput _self;
  final $Res Function(_TenvioBulkInput) _then;

/// Create a copy of TenvioBulkInput
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? customProperties = null,Object? matrixId = freezed,Object? quantity = freezed,Object? warehouseId = freezed,}) {
  return _then(_TenvioBulkInput(
customProperties: null == customProperties ? _self.customProperties : customProperties // ignore: cast_nullable_to_non_nullable
as Map<String, dynamic>,matrixId: freezed == matrixId ? _self.matrixId : matrixId // ignore: cast_nullable_to_non_nullable
as String?,quantity: freezed == quantity ? _self.quantity : quantity // ignore: cast_nullable_to_non_nullable
as int?,warehouseId: freezed == warehouseId ? _self.warehouseId : warehouseId // ignore: cast_nullable_to_non_nullable
as String?,
  ));
}


}


/// @nodoc
mixin _$TenvioItemQuantity {

/// [quantity] is the requested quantity of the matrix item.
 int? get quantity;/// [loadedQuantity] is the quantity of the matrix item already loaded in the order.
 int? get loadedQuantity;/// [matrixId] is the identifier of the matrix item.
 String? get matrixId;/// [matrix] is the matrix item.
 TenvioMatrixItem? get matrix;/// [orderId] is the identifier of the order.
 String? get orderId;/// [order] is the order.
 TenvioOrder? get order;
/// Create a copy of TenvioItemQuantity
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioItemQuantityCopyWith<TenvioItemQuantity> get copyWith => _$TenvioItemQuantityCopyWithImpl<TenvioItemQuantity>(this as TenvioItemQuantity, _$identity);

  /// Serializes this TenvioItemQuantity to a JSON map.
  Map<String, dynamic> toJson();


@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is TenvioItemQuantity&&(identical(other.quantity, quantity) || other.quantity == quantity)&&(identical(other.loadedQuantity, loadedQuantity) || other.loadedQuantity == loadedQuantity)&&(identical(other.matrixId, matrixId) || other.matrixId == matrixId)&&(identical(other.matrix, matrix) || other.matrix == matrix)&&(identical(other.orderId, orderId) || other.orderId == orderId)&&(identical(other.order, order) || other.order == order));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,quantity,loadedQuantity,matrixId,matrix,orderId,order);

@override
String toString() {
  return 'TenvioItemQuantity(quantity: $quantity, loadedQuantity: $loadedQuantity, matrixId: $matrixId, matrix: $matrix, orderId: $orderId, order: $order)';
}


}

/// @nodoc
abstract mixin class $TenvioItemQuantityCopyWith<$Res>  {
  factory $TenvioItemQuantityCopyWith(TenvioItemQuantity value, $Res Function(TenvioItemQuantity) _then) = _$TenvioItemQuantityCopyWithImpl;
@useResult
$Res call({
 int? quantity, int? loadedQuantity, String? matrixId, TenvioMatrixItem? matrix, String? orderId, TenvioOrder? order
});


$TenvioMatrixItemCopyWith<$Res>? get matrix;$TenvioOrderCopyWith<$Res>? get order;

}
/// @nodoc
class _$TenvioItemQuantityCopyWithImpl<$Res>
    implements $TenvioItemQuantityCopyWith<$Res> {
  _$TenvioItemQuantityCopyWithImpl(this._self, this._then);

  final TenvioItemQuantity _self;
  final $Res Function(TenvioItemQuantity) _then;

/// Create a copy of TenvioItemQuantity
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? quantity = freezed,Object? loadedQuantity = freezed,Object? matrixId = freezed,Object? matrix = freezed,Object? orderId = freezed,Object? order = freezed,}) {
  return _then(_self.copyWith(
quantity: freezed == quantity ? _self.quantity : quantity // ignore: cast_nullable_to_non_nullable
as int?,loadedQuantity: freezed == loadedQuantity ? _self.loadedQuantity : loadedQuantity // ignore: cast_nullable_to_non_nullable
as int?,matrixId: freezed == matrixId ? _self.matrixId : matrixId // ignore: cast_nullable_to_non_nullable
as String?,matrix: freezed == matrix ? _self.matrix : matrix // ignore: cast_nullable_to_non_nullable
as TenvioMatrixItem?,orderId: freezed == orderId ? _self.orderId : orderId // ignore: cast_nullable_to_non_nullable
as String?,order: freezed == order ? _self.order : order // ignore: cast_nullable_to_non_nullable
as TenvioOrder?,
  ));
}
/// Create a copy of TenvioItemQuantity
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioMatrixItemCopyWith<$Res>? get matrix {
    if (_self.matrix == null) {
    return null;
  }

  return $TenvioMatrixItemCopyWith<$Res>(_self.matrix!, (value) {
    return _then(_self.copyWith(matrix: value));
  });
}/// Create a copy of TenvioItemQuantity
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioOrderCopyWith<$Res>? get order {
    if (_self.order == null) {
    return null;
  }

  return $TenvioOrderCopyWith<$Res>(_self.order!, (value) {
    return _then(_self.copyWith(order: value));
  });
}
}


/// Adds pattern-matching-related methods to [TenvioItemQuantity].
extension TenvioItemQuantityPatterns on TenvioItemQuantity {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioItemQuantity value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioItemQuantity() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioItemQuantity value)  $default,){
final _that = this;
switch (_that) {
case _TenvioItemQuantity():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioItemQuantity value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioItemQuantity() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( int? quantity,  int? loadedQuantity,  String? matrixId,  TenvioMatrixItem? matrix,  String? orderId,  TenvioOrder? order)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioItemQuantity() when $default != null:
return $default(_that.quantity,_that.loadedQuantity,_that.matrixId,_that.matrix,_that.orderId,_that.order);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( int? quantity,  int? loadedQuantity,  String? matrixId,  TenvioMatrixItem? matrix,  String? orderId,  TenvioOrder? order)  $default,) {final _that = this;
switch (_that) {
case _TenvioItemQuantity():
return $default(_that.quantity,_that.loadedQuantity,_that.matrixId,_that.matrix,_that.orderId,_that.order);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( int? quantity,  int? loadedQuantity,  String? matrixId,  TenvioMatrixItem? matrix,  String? orderId,  TenvioOrder? order)?  $default,) {final _that = this;
switch (_that) {
case _TenvioItemQuantity() when $default != null:
return $default(_that.quantity,_that.loadedQuantity,_that.matrixId,_that.matrix,_that.orderId,_that.order);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioItemQuantity extends TenvioItemQuantity {
  const _TenvioItemQuantity({this.quantity, this.loadedQuantity, this.matrixId, this.matrix, this.orderId, this.order}): super._();
  factory _TenvioItemQuantity.fromJson(Map<String, dynamic> json) => _$TenvioItemQuantityFromJson(json);

/// [quantity] is the requested quantity of the matrix item.
@override final  int? quantity;
/// [loadedQuantity] is the quantity of the matrix item already loaded in the order.
@override final  int? loadedQuantity;
/// [matrixId] is the identifier of the matrix item.
@override final  String? matrixId;
/// [matrix] is the matrix item.
@override final  TenvioMatrixItem? matrix;
/// [orderId] is the identifier of the order.
@override final  String? orderId;
/// [order] is the order.
@override final  TenvioOrder? order;

/// Create a copy of TenvioItemQuantity
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioItemQuantityCopyWith<_TenvioItemQuantity> get copyWith => __$TenvioItemQuantityCopyWithImpl<_TenvioItemQuantity>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioItemQuantityToJson(this, );
}

@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is _TenvioItemQuantity&&(identical(other.quantity, quantity) || other.quantity == quantity)&&(identical(other.loadedQuantity, loadedQuantity) || other.loadedQuantity == loadedQuantity)&&(identical(other.matrixId, matrixId) || other.matrixId == matrixId)&&(identical(other.matrix, matrix) || other.matrix == matrix)&&(identical(other.orderId, orderId) || other.orderId == orderId)&&(identical(other.order, order) || other.order == order));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,quantity,loadedQuantity,matrixId,matrix,orderId,order);

@override
String toString() {
  return 'TenvioItemQuantity(quantity: $quantity, loadedQuantity: $loadedQuantity, matrixId: $matrixId, matrix: $matrix, orderId: $orderId, order: $order)';
}


}

/// @nodoc
abstract mixin class _$TenvioItemQuantityCopyWith<$Res> implements $TenvioItemQuantityCopyWith<$Res> {
  factory _$TenvioItemQuantityCopyWith(_TenvioItemQuantity value, $Res Function(_TenvioItemQuantity) _then) = __$TenvioItemQuantityCopyWithImpl;
@override @useResult
$Res call({
 int? quantity, int? loadedQuantity, String? matrixId, TenvioMatrixItem? matrix, String? orderId, TenvioOrder? order
});


@override $TenvioMatrixItemCopyWith<$Res>? get matrix;@override $TenvioOrderCopyWith<$Res>? get order;

}
/// @nodoc
class __$TenvioItemQuantityCopyWithImpl<$Res>
    implements _$TenvioItemQuantityCopyWith<$Res> {
  __$TenvioItemQuantityCopyWithImpl(this._self, this._then);

  final _TenvioItemQuantity _self;
  final $Res Function(_TenvioItemQuantity) _then;

/// Create a copy of TenvioItemQuantity
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? quantity = freezed,Object? loadedQuantity = freezed,Object? matrixId = freezed,Object? matrix = freezed,Object? orderId = freezed,Object? order = freezed,}) {
  return _then(_TenvioItemQuantity(
quantity: freezed == quantity ? _self.quantity : quantity // ignore: cast_nullable_to_non_nullable
as int?,loadedQuantity: freezed == loadedQuantity ? _self.loadedQuantity : loadedQuantity // ignore: cast_nullable_to_non_nullable
as int?,matrixId: freezed == matrixId ? _self.matrixId : matrixId // ignore: cast_nullable_to_non_nullable
as String?,matrix: freezed == matrix ? _self.matrix : matrix // ignore: cast_nullable_to_non_nullable
as TenvioMatrixItem?,orderId: freezed == orderId ? _self.orderId : orderId // ignore: cast_nullable_to_non_nullable
as String?,order: freezed == order ? _self.order : order // ignore: cast_nullable_to_non_nullable
as TenvioOrder?,
  ));
}

/// Create a copy of TenvioItemQuantity
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioMatrixItemCopyWith<$Res>? get matrix {
    if (_self.matrix == null) {
    return null;
  }

  return $TenvioMatrixItemCopyWith<$Res>(_self.matrix!, (value) {
    return _then(_self.copyWith(matrix: value));
  });
}/// Create a copy of TenvioItemQuantity
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioOrderCopyWith<$Res>? get order {
    if (_self.order == null) {
    return null;
  }

  return $TenvioOrderCopyWith<$Res>(_self.order!, (value) {
    return _then(_self.copyWith(order: value));
  });
}
}


/// @nodoc
mixin _$TenvioItemQuantityInput {

/// [quantity] is the requested quantity of the matrix item. Defaults to `0`.
 int get quantity;/// [quantity] is the requested quantity of the matrix item. Defaults to `0`.
 set quantity(int value);/// [matrixId] is the identifier of the matrix item.
 String? get matrixId;/// [matrixId] is the identifier of the matrix item.
 set matrixId(String? value);
/// Create a copy of TenvioItemQuantityInput
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioItemQuantityInputCopyWith<TenvioItemQuantityInput> get copyWith => _$TenvioItemQuantityInputCopyWithImpl<TenvioItemQuantityInput>(this as TenvioItemQuantityInput, _$identity);

  /// Serializes this TenvioItemQuantityInput to a JSON map.
  Map<String, dynamic> toJson();




@override
String toString() {
  return 'TenvioItemQuantityInput(quantity: $quantity, matrixId: $matrixId)';
}


}

/// @nodoc
abstract mixin class $TenvioItemQuantityInputCopyWith<$Res>  {
  factory $TenvioItemQuantityInputCopyWith(TenvioItemQuantityInput value, $Res Function(TenvioItemQuantityInput) _then) = _$TenvioItemQuantityInputCopyWithImpl;
@useResult
$Res call({
 int quantity, String? matrixId
});




}
/// @nodoc
class _$TenvioItemQuantityInputCopyWithImpl<$Res>
    implements $TenvioItemQuantityInputCopyWith<$Res> {
  _$TenvioItemQuantityInputCopyWithImpl(this._self, this._then);

  final TenvioItemQuantityInput _self;
  final $Res Function(TenvioItemQuantityInput) _then;

/// Create a copy of TenvioItemQuantityInput
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? quantity = null,Object? matrixId = freezed,}) {
  return _then(_self.copyWith(
quantity: null == quantity ? _self.quantity : quantity // ignore: cast_nullable_to_non_nullable
as int,matrixId: freezed == matrixId ? _self.matrixId : matrixId // ignore: cast_nullable_to_non_nullable
as String?,
  ));
}

}


/// Adds pattern-matching-related methods to [TenvioItemQuantityInput].
extension TenvioItemQuantityInputPatterns on TenvioItemQuantityInput {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioItemQuantityInput value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioItemQuantityInput() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioItemQuantityInput value)  $default,){
final _that = this;
switch (_that) {
case _TenvioItemQuantityInput():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioItemQuantityInput value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioItemQuantityInput() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( int quantity,  String? matrixId)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioItemQuantityInput() when $default != null:
return $default(_that.quantity,_that.matrixId);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( int quantity,  String? matrixId)  $default,) {final _that = this;
switch (_that) {
case _TenvioItemQuantityInput():
return $default(_that.quantity,_that.matrixId);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( int quantity,  String? matrixId)?  $default,) {final _that = this;
switch (_that) {
case _TenvioItemQuantityInput() when $default != null:
return $default(_that.quantity,_that.matrixId);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioItemQuantityInput extends TenvioItemQuantityInput {
   _TenvioItemQuantityInput({this.quantity = 0, this.matrixId}): super._();
  factory _TenvioItemQuantityInput.fromJson(Map<String, dynamic> json) => _$TenvioItemQuantityInputFromJson(json);

/// [quantity] is the requested quantity of the matrix item. Defaults to `0`.
@override@JsonKey()  int quantity;
/// [matrixId] is the identifier of the matrix item.
@override  String? matrixId;

/// Create a copy of TenvioItemQuantityInput
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioItemQuantityInputCopyWith<_TenvioItemQuantityInput> get copyWith => __$TenvioItemQuantityInputCopyWithImpl<_TenvioItemQuantityInput>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioItemQuantityInputToJson(this, );
}



@override
String toString() {
  return 'TenvioItemQuantityInput(quantity: $quantity, matrixId: $matrixId)';
}


}

/// @nodoc
abstract mixin class _$TenvioItemQuantityInputCopyWith<$Res> implements $TenvioItemQuantityInputCopyWith<$Res> {
  factory _$TenvioItemQuantityInputCopyWith(_TenvioItemQuantityInput value, $Res Function(_TenvioItemQuantityInput) _then) = __$TenvioItemQuantityInputCopyWithImpl;
@override @useResult
$Res call({
 int quantity, String? matrixId
});




}
/// @nodoc
class __$TenvioItemQuantityInputCopyWithImpl<$Res>
    implements _$TenvioItemQuantityInputCopyWith<$Res> {
  __$TenvioItemQuantityInputCopyWithImpl(this._self, this._then);

  final _TenvioItemQuantityInput _self;
  final $Res Function(_TenvioItemQuantityInput) _then;

/// Create a copy of TenvioItemQuantityInput
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? quantity = null,Object? matrixId = freezed,}) {
  return _then(_TenvioItemQuantityInput(
quantity: null == quantity ? _self.quantity : quantity // ignore: cast_nullable_to_non_nullable
as int,matrixId: freezed == matrixId ? _self.matrixId : matrixId // ignore: cast_nullable_to_non_nullable
as String?,
  ));
}


}


/// @nodoc
mixin _$TenvioMatrixItem {

/// [id] is the unique identifier of the matrix item.
 String get id;/// [name] is the name of the matrix item.
 String get name;/// [image] is the image of the matrix item.
 String? get image;/// [code] is the code of the matrix item, it can be the barcode, the SKU or an autogenerated code.
 String? get code;/// [qrCode] is the QR code of the matrix item, it contains the URI `tenvio://matrix/:id`.
 String? get qrCode;/// [weight] is the weight of the matrix item.
 double? get weight;/// [width] is the width of the matrix item.
 double? get width;/// [height] is the height of the matrix item.
 double? get height;/// [customProperties] is the definition of the custom properties of the matrix item.
 List<TenvioCustomProperty>? get customProperties;/// [createdAt] is the date when the matrix item was created.
@TimestampOrNullConverter() DateTime? get createdAt;/// [updatedAt] is the date when the matrix item was updated.
@TimestampOrNullConverter() DateTime? get updatedAt;/// [items] is the list of physical items linked to the matrix item.
 List<TenvioItem>? get items;/// [orders] is the list of orders that request this matrix item.
 List<TenvioItemQuantity>? get orders;/// [totalOrdered] is the total quantity of this matrix item requested across its orders.
 int? get totalOrdered;
/// Create a copy of TenvioMatrixItem
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioMatrixItemCopyWith<TenvioMatrixItem> get copyWith => _$TenvioMatrixItemCopyWithImpl<TenvioMatrixItem>(this as TenvioMatrixItem, _$identity);

  /// Serializes this TenvioMatrixItem to a JSON map.
  Map<String, dynamic> toJson();


@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is TenvioMatrixItem&&(identical(other.id, id) || other.id == id)&&(identical(other.name, name) || other.name == name)&&(identical(other.image, image) || other.image == image)&&(identical(other.code, code) || other.code == code)&&(identical(other.qrCode, qrCode) || other.qrCode == qrCode)&&(identical(other.weight, weight) || other.weight == weight)&&(identical(other.width, width) || other.width == width)&&(identical(other.height, height) || other.height == height)&&const DeepCollectionEquality().equals(other.customProperties, customProperties)&&(identical(other.createdAt, createdAt) || other.createdAt == createdAt)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt)&&const DeepCollectionEquality().equals(other.items, items)&&const DeepCollectionEquality().equals(other.orders, orders)&&(identical(other.totalOrdered, totalOrdered) || other.totalOrdered == totalOrdered));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,id,name,image,code,qrCode,weight,width,height,const DeepCollectionEquality().hash(customProperties),createdAt,updatedAt,const DeepCollectionEquality().hash(items),const DeepCollectionEquality().hash(orders),totalOrdered);

@override
String toString() {
  return 'TenvioMatrixItem(id: $id, name: $name, image: $image, code: $code, qrCode: $qrCode, weight: $weight, width: $width, height: $height, customProperties: $customProperties, createdAt: $createdAt, updatedAt: $updatedAt, items: $items, orders: $orders, totalOrdered: $totalOrdered)';
}


}

/// @nodoc
abstract mixin class $TenvioMatrixItemCopyWith<$Res>  {
  factory $TenvioMatrixItemCopyWith(TenvioMatrixItem value, $Res Function(TenvioMatrixItem) _then) = _$TenvioMatrixItemCopyWithImpl;
@useResult
$Res call({
 String id, String name, String? image, String? code, String? qrCode, double? weight, double? width, double? height, List<TenvioCustomProperty>? customProperties,@TimestampOrNullConverter() DateTime? createdAt,@TimestampOrNullConverter() DateTime? updatedAt, List<TenvioItem>? items, List<TenvioItemQuantity>? orders, int? totalOrdered
});




}
/// @nodoc
class _$TenvioMatrixItemCopyWithImpl<$Res>
    implements $TenvioMatrixItemCopyWith<$Res> {
  _$TenvioMatrixItemCopyWithImpl(this._self, this._then);

  final TenvioMatrixItem _self;
  final $Res Function(TenvioMatrixItem) _then;

/// Create a copy of TenvioMatrixItem
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? id = null,Object? name = null,Object? image = freezed,Object? code = freezed,Object? qrCode = freezed,Object? weight = freezed,Object? width = freezed,Object? height = freezed,Object? customProperties = freezed,Object? createdAt = freezed,Object? updatedAt = freezed,Object? items = freezed,Object? orders = freezed,Object? totalOrdered = freezed,}) {
  return _then(_self.copyWith(
id: null == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String,name: null == name ? _self.name : name // ignore: cast_nullable_to_non_nullable
as String,image: freezed == image ? _self.image : image // ignore: cast_nullable_to_non_nullable
as String?,code: freezed == code ? _self.code : code // ignore: cast_nullable_to_non_nullable
as String?,qrCode: freezed == qrCode ? _self.qrCode : qrCode // ignore: cast_nullable_to_non_nullable
as String?,weight: freezed == weight ? _self.weight : weight // ignore: cast_nullable_to_non_nullable
as double?,width: freezed == width ? _self.width : width // ignore: cast_nullable_to_non_nullable
as double?,height: freezed == height ? _self.height : height // ignore: cast_nullable_to_non_nullable
as double?,customProperties: freezed == customProperties ? _self.customProperties : customProperties // ignore: cast_nullable_to_non_nullable
as List<TenvioCustomProperty>?,createdAt: freezed == createdAt ? _self.createdAt : createdAt // ignore: cast_nullable_to_non_nullable
as DateTime?,updatedAt: freezed == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime?,items: freezed == items ? _self.items : items // ignore: cast_nullable_to_non_nullable
as List<TenvioItem>?,orders: freezed == orders ? _self.orders : orders // ignore: cast_nullable_to_non_nullable
as List<TenvioItemQuantity>?,totalOrdered: freezed == totalOrdered ? _self.totalOrdered : totalOrdered // ignore: cast_nullable_to_non_nullable
as int?,
  ));
}

}


/// Adds pattern-matching-related methods to [TenvioMatrixItem].
extension TenvioMatrixItemPatterns on TenvioMatrixItem {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioMatrixItem value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioMatrixItem() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioMatrixItem value)  $default,){
final _that = this;
switch (_that) {
case _TenvioMatrixItem():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioMatrixItem value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioMatrixItem() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String id,  String name,  String? image,  String? code,  String? qrCode,  double? weight,  double? width,  double? height,  List<TenvioCustomProperty>? customProperties, @TimestampOrNullConverter()  DateTime? createdAt, @TimestampOrNullConverter()  DateTime? updatedAt,  List<TenvioItem>? items,  List<TenvioItemQuantity>? orders,  int? totalOrdered)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioMatrixItem() when $default != null:
return $default(_that.id,_that.name,_that.image,_that.code,_that.qrCode,_that.weight,_that.width,_that.height,_that.customProperties,_that.createdAt,_that.updatedAt,_that.items,_that.orders,_that.totalOrdered);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String id,  String name,  String? image,  String? code,  String? qrCode,  double? weight,  double? width,  double? height,  List<TenvioCustomProperty>? customProperties, @TimestampOrNullConverter()  DateTime? createdAt, @TimestampOrNullConverter()  DateTime? updatedAt,  List<TenvioItem>? items,  List<TenvioItemQuantity>? orders,  int? totalOrdered)  $default,) {final _that = this;
switch (_that) {
case _TenvioMatrixItem():
return $default(_that.id,_that.name,_that.image,_that.code,_that.qrCode,_that.weight,_that.width,_that.height,_that.customProperties,_that.createdAt,_that.updatedAt,_that.items,_that.orders,_that.totalOrdered);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String id,  String name,  String? image,  String? code,  String? qrCode,  double? weight,  double? width,  double? height,  List<TenvioCustomProperty>? customProperties, @TimestampOrNullConverter()  DateTime? createdAt, @TimestampOrNullConverter()  DateTime? updatedAt,  List<TenvioItem>? items,  List<TenvioItemQuantity>? orders,  int? totalOrdered)?  $default,) {final _that = this;
switch (_that) {
case _TenvioMatrixItem() when $default != null:
return $default(_that.id,_that.name,_that.image,_that.code,_that.qrCode,_that.weight,_that.width,_that.height,_that.customProperties,_that.createdAt,_that.updatedAt,_that.items,_that.orders,_that.totalOrdered);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioMatrixItem extends TenvioMatrixItem {
  const _TenvioMatrixItem({required this.id, required this.name, this.image, this.code, this.qrCode, this.weight, this.width, this.height, this.customProperties, @TimestampOrNullConverter() this.createdAt, @TimestampOrNullConverter() this.updatedAt, this.items, this.orders, this.totalOrdered}): super._();
  factory _TenvioMatrixItem.fromJson(Map<String, dynamic> json) => _$TenvioMatrixItemFromJson(json);

/// [id] is the unique identifier of the matrix item.
@override final  String id;
/// [name] is the name of the matrix item.
@override final  String name;
/// [image] is the image of the matrix item.
@override final  String? image;
/// [code] is the code of the matrix item, it can be the barcode, the SKU or an autogenerated code.
@override final  String? code;
/// [qrCode] is the QR code of the matrix item, it contains the URI `tenvio://matrix/:id`.
@override final  String? qrCode;
/// [weight] is the weight of the matrix item.
@override final  double? weight;
/// [width] is the width of the matrix item.
@override final  double? width;
/// [height] is the height of the matrix item.
@override final  double? height;
/// [customProperties] is the definition of the custom properties of the matrix item.
@override final  List<TenvioCustomProperty>? customProperties;
/// [createdAt] is the date when the matrix item was created.
@override@TimestampOrNullConverter() final  DateTime? createdAt;
/// [updatedAt] is the date when the matrix item was updated.
@override@TimestampOrNullConverter() final  DateTime? updatedAt;
/// [items] is the list of physical items linked to the matrix item.
@override final  List<TenvioItem>? items;
/// [orders] is the list of orders that request this matrix item.
@override final  List<TenvioItemQuantity>? orders;
/// [totalOrdered] is the total quantity of this matrix item requested across its orders.
@override final  int? totalOrdered;

/// Create a copy of TenvioMatrixItem
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioMatrixItemCopyWith<_TenvioMatrixItem> get copyWith => __$TenvioMatrixItemCopyWithImpl<_TenvioMatrixItem>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioMatrixItemToJson(this, );
}

@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is _TenvioMatrixItem&&(identical(other.id, id) || other.id == id)&&(identical(other.name, name) || other.name == name)&&(identical(other.image, image) || other.image == image)&&(identical(other.code, code) || other.code == code)&&(identical(other.qrCode, qrCode) || other.qrCode == qrCode)&&(identical(other.weight, weight) || other.weight == weight)&&(identical(other.width, width) || other.width == width)&&(identical(other.height, height) || other.height == height)&&const DeepCollectionEquality().equals(other.customProperties, customProperties)&&(identical(other.createdAt, createdAt) || other.createdAt == createdAt)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt)&&const DeepCollectionEquality().equals(other.items, items)&&const DeepCollectionEquality().equals(other.orders, orders)&&(identical(other.totalOrdered, totalOrdered) || other.totalOrdered == totalOrdered));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,id,name,image,code,qrCode,weight,width,height,const DeepCollectionEquality().hash(customProperties),createdAt,updatedAt,const DeepCollectionEquality().hash(items),const DeepCollectionEquality().hash(orders),totalOrdered);

@override
String toString() {
  return 'TenvioMatrixItem(id: $id, name: $name, image: $image, code: $code, qrCode: $qrCode, weight: $weight, width: $width, height: $height, customProperties: $customProperties, createdAt: $createdAt, updatedAt: $updatedAt, items: $items, orders: $orders, totalOrdered: $totalOrdered)';
}


}

/// @nodoc
abstract mixin class _$TenvioMatrixItemCopyWith<$Res> implements $TenvioMatrixItemCopyWith<$Res> {
  factory _$TenvioMatrixItemCopyWith(_TenvioMatrixItem value, $Res Function(_TenvioMatrixItem) _then) = __$TenvioMatrixItemCopyWithImpl;
@override @useResult
$Res call({
 String id, String name, String? image, String? code, String? qrCode, double? weight, double? width, double? height, List<TenvioCustomProperty>? customProperties,@TimestampOrNullConverter() DateTime? createdAt,@TimestampOrNullConverter() DateTime? updatedAt, List<TenvioItem>? items, List<TenvioItemQuantity>? orders, int? totalOrdered
});




}
/// @nodoc
class __$TenvioMatrixItemCopyWithImpl<$Res>
    implements _$TenvioMatrixItemCopyWith<$Res> {
  __$TenvioMatrixItemCopyWithImpl(this._self, this._then);

  final _TenvioMatrixItem _self;
  final $Res Function(_TenvioMatrixItem) _then;

/// Create a copy of TenvioMatrixItem
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? id = null,Object? name = null,Object? image = freezed,Object? code = freezed,Object? qrCode = freezed,Object? weight = freezed,Object? width = freezed,Object? height = freezed,Object? customProperties = freezed,Object? createdAt = freezed,Object? updatedAt = freezed,Object? items = freezed,Object? orders = freezed,Object? totalOrdered = freezed,}) {
  return _then(_TenvioMatrixItem(
id: null == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String,name: null == name ? _self.name : name // ignore: cast_nullable_to_non_nullable
as String,image: freezed == image ? _self.image : image // ignore: cast_nullable_to_non_nullable
as String?,code: freezed == code ? _self.code : code // ignore: cast_nullable_to_non_nullable
as String?,qrCode: freezed == qrCode ? _self.qrCode : qrCode // ignore: cast_nullable_to_non_nullable
as String?,weight: freezed == weight ? _self.weight : weight // ignore: cast_nullable_to_non_nullable
as double?,width: freezed == width ? _self.width : width // ignore: cast_nullable_to_non_nullable
as double?,height: freezed == height ? _self.height : height // ignore: cast_nullable_to_non_nullable
as double?,customProperties: freezed == customProperties ? _self.customProperties : customProperties // ignore: cast_nullable_to_non_nullable
as List<TenvioCustomProperty>?,createdAt: freezed == createdAt ? _self.createdAt : createdAt // ignore: cast_nullable_to_non_nullable
as DateTime?,updatedAt: freezed == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime?,items: freezed == items ? _self.items : items // ignore: cast_nullable_to_non_nullable
as List<TenvioItem>?,orders: freezed == orders ? _self.orders : orders // ignore: cast_nullable_to_non_nullable
as List<TenvioItemQuantity>?,totalOrdered: freezed == totalOrdered ? _self.totalOrdered : totalOrdered // ignore: cast_nullable_to_non_nullable
as int?,
  ));
}


}


/// @nodoc
mixin _$TenvioMatrixItemInput {

/// [id] is the unique identifier of the matrix item, or `null` when creating a new one.
 String? get id;/// [id] is the unique identifier of the matrix item, or `null` when creating a new one.
 set id(String? value);/// [name] is the name of the matrix item. Defaults to an empty string.
 String get name;/// [name] is the name of the matrix item. Defaults to an empty string.
 set name(String value);/// [image] is the image of the matrix item.
 String? get image;/// [image] is the image of the matrix item.
 set image(String? value);/// [code] is the code of the matrix item, it can be the barcode or an autogenerated code. Defaults to an empty
/// string.
 String get code;/// [code] is the code of the matrix item, it can be the barcode or an autogenerated code. Defaults to an empty
/// string.
 set code(String value);/// [weight] is the weight of the matrix item.
 double? get weight;/// [weight] is the weight of the matrix item.
 set weight(double? value);/// [width] is the width of the matrix item.
 double? get width;/// [width] is the width of the matrix item.
 set width(double? value);/// [height] is the height of the matrix item.
 double? get height;/// [height] is the height of the matrix item.
 set height(double? value);/// [customProperties] is the definition of the custom properties of the matrix item. Defaults to an empty list.
 List<TenvioCustomPropertyInput> get customProperties;/// [customProperties] is the definition of the custom properties of the matrix item. Defaults to an empty list.
 set customProperties(List<TenvioCustomPropertyInput> value);
/// Create a copy of TenvioMatrixItemInput
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioMatrixItemInputCopyWith<TenvioMatrixItemInput> get copyWith => _$TenvioMatrixItemInputCopyWithImpl<TenvioMatrixItemInput>(this as TenvioMatrixItemInput, _$identity);

  /// Serializes this TenvioMatrixItemInput to a JSON map.
  Map<String, dynamic> toJson();




@override
String toString() {
  return 'TenvioMatrixItemInput(id: $id, name: $name, image: $image, code: $code, weight: $weight, width: $width, height: $height, customProperties: $customProperties)';
}


}

/// @nodoc
abstract mixin class $TenvioMatrixItemInputCopyWith<$Res>  {
  factory $TenvioMatrixItemInputCopyWith(TenvioMatrixItemInput value, $Res Function(TenvioMatrixItemInput) _then) = _$TenvioMatrixItemInputCopyWithImpl;
@useResult
$Res call({
 String? id, String name, String? image, String code, double? weight, double? width, double? height, List<TenvioCustomPropertyInput> customProperties
});




}
/// @nodoc
class _$TenvioMatrixItemInputCopyWithImpl<$Res>
    implements $TenvioMatrixItemInputCopyWith<$Res> {
  _$TenvioMatrixItemInputCopyWithImpl(this._self, this._then);

  final TenvioMatrixItemInput _self;
  final $Res Function(TenvioMatrixItemInput) _then;

/// Create a copy of TenvioMatrixItemInput
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? id = freezed,Object? name = null,Object? image = freezed,Object? code = null,Object? weight = freezed,Object? width = freezed,Object? height = freezed,Object? customProperties = null,}) {
  return _then(_self.copyWith(
id: freezed == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String?,name: null == name ? _self.name : name // ignore: cast_nullable_to_non_nullable
as String,image: freezed == image ? _self.image : image // ignore: cast_nullable_to_non_nullable
as String?,code: null == code ? _self.code : code // ignore: cast_nullable_to_non_nullable
as String,weight: freezed == weight ? _self.weight : weight // ignore: cast_nullable_to_non_nullable
as double?,width: freezed == width ? _self.width : width // ignore: cast_nullable_to_non_nullable
as double?,height: freezed == height ? _self.height : height // ignore: cast_nullable_to_non_nullable
as double?,customProperties: null == customProperties ? _self.customProperties : customProperties // ignore: cast_nullable_to_non_nullable
as List<TenvioCustomPropertyInput>,
  ));
}

}


/// Adds pattern-matching-related methods to [TenvioMatrixItemInput].
extension TenvioMatrixItemInputPatterns on TenvioMatrixItemInput {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioMatrixItemInput value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioMatrixItemInput() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioMatrixItemInput value)  $default,){
final _that = this;
switch (_that) {
case _TenvioMatrixItemInput():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioMatrixItemInput value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioMatrixItemInput() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String? id,  String name,  String? image,  String code,  double? weight,  double? width,  double? height,  List<TenvioCustomPropertyInput> customProperties)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioMatrixItemInput() when $default != null:
return $default(_that.id,_that.name,_that.image,_that.code,_that.weight,_that.width,_that.height,_that.customProperties);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String? id,  String name,  String? image,  String code,  double? weight,  double? width,  double? height,  List<TenvioCustomPropertyInput> customProperties)  $default,) {final _that = this;
switch (_that) {
case _TenvioMatrixItemInput():
return $default(_that.id,_that.name,_that.image,_that.code,_that.weight,_that.width,_that.height,_that.customProperties);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String? id,  String name,  String? image,  String code,  double? weight,  double? width,  double? height,  List<TenvioCustomPropertyInput> customProperties)?  $default,) {final _that = this;
switch (_that) {
case _TenvioMatrixItemInput() when $default != null:
return $default(_that.id,_that.name,_that.image,_that.code,_that.weight,_that.width,_that.height,_that.customProperties);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioMatrixItemInput extends TenvioMatrixItemInput {
   _TenvioMatrixItemInput({this.id, this.name = '', this.image, this.code = '', this.weight, this.width, this.height, this.customProperties = const []}): super._();
  factory _TenvioMatrixItemInput.fromJson(Map<String, dynamic> json) => _$TenvioMatrixItemInputFromJson(json);

/// [id] is the unique identifier of the matrix item, or `null` when creating a new one.
@override  String? id;
/// [name] is the name of the matrix item. Defaults to an empty string.
@override@JsonKey()  String name;
/// [image] is the image of the matrix item.
@override  String? image;
/// [code] is the code of the matrix item, it can be the barcode or an autogenerated code. Defaults to an empty
/// string.
@override@JsonKey()  String code;
/// [weight] is the weight of the matrix item.
@override  double? weight;
/// [width] is the width of the matrix item.
@override  double? width;
/// [height] is the height of the matrix item.
@override  double? height;
/// [customProperties] is the definition of the custom properties of the matrix item. Defaults to an empty list.
@override@JsonKey()  List<TenvioCustomPropertyInput> customProperties;

/// Create a copy of TenvioMatrixItemInput
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioMatrixItemInputCopyWith<_TenvioMatrixItemInput> get copyWith => __$TenvioMatrixItemInputCopyWithImpl<_TenvioMatrixItemInput>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioMatrixItemInputToJson(this, );
}



@override
String toString() {
  return 'TenvioMatrixItemInput(id: $id, name: $name, image: $image, code: $code, weight: $weight, width: $width, height: $height, customProperties: $customProperties)';
}


}

/// @nodoc
abstract mixin class _$TenvioMatrixItemInputCopyWith<$Res> implements $TenvioMatrixItemInputCopyWith<$Res> {
  factory _$TenvioMatrixItemInputCopyWith(_TenvioMatrixItemInput value, $Res Function(_TenvioMatrixItemInput) _then) = __$TenvioMatrixItemInputCopyWithImpl;
@override @useResult
$Res call({
 String? id, String name, String? image, String code, double? weight, double? width, double? height, List<TenvioCustomPropertyInput> customProperties
});




}
/// @nodoc
class __$TenvioMatrixItemInputCopyWithImpl<$Res>
    implements _$TenvioMatrixItemInputCopyWith<$Res> {
  __$TenvioMatrixItemInputCopyWithImpl(this._self, this._then);

  final _TenvioMatrixItemInput _self;
  final $Res Function(_TenvioMatrixItemInput) _then;

/// Create a copy of TenvioMatrixItemInput
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? id = freezed,Object? name = null,Object? image = freezed,Object? code = null,Object? weight = freezed,Object? width = freezed,Object? height = freezed,Object? customProperties = null,}) {
  return _then(_TenvioMatrixItemInput(
id: freezed == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String?,name: null == name ? _self.name : name // ignore: cast_nullable_to_non_nullable
as String,image: freezed == image ? _self.image : image // ignore: cast_nullable_to_non_nullable
as String?,code: null == code ? _self.code : code // ignore: cast_nullable_to_non_nullable
as String,weight: freezed == weight ? _self.weight : weight // ignore: cast_nullable_to_non_nullable
as double?,width: freezed == width ? _self.width : width // ignore: cast_nullable_to_non_nullable
as double?,height: freezed == height ? _self.height : height // ignore: cast_nullable_to_non_nullable
as double?,customProperties: null == customProperties ? _self.customProperties : customProperties // ignore: cast_nullable_to_non_nullable
as List<TenvioCustomPropertyInput>,
  ));
}


}


/// @nodoc
mixin _$TenvioMonitorAccess {

/// [reception] indicates if the user can monitor the reception.
 bool get reception;/// [warehouse] indicates if the user can monitor the warehouse.
 bool get warehouse;/// [dispatch] indicates if the user can monitor the dispatch.
 bool get dispatch;
/// Create a copy of TenvioMonitorAccess
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioMonitorAccessCopyWith<TenvioMonitorAccess> get copyWith => _$TenvioMonitorAccessCopyWithImpl<TenvioMonitorAccess>(this as TenvioMonitorAccess, _$identity);

  /// Serializes this TenvioMonitorAccess to a JSON map.
  Map<String, dynamic> toJson();


@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is TenvioMonitorAccess&&(identical(other.reception, reception) || other.reception == reception)&&(identical(other.warehouse, warehouse) || other.warehouse == warehouse)&&(identical(other.dispatch, dispatch) || other.dispatch == dispatch));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,reception,warehouse,dispatch);

@override
String toString() {
  return 'TenvioMonitorAccess(reception: $reception, warehouse: $warehouse, dispatch: $dispatch)';
}


}

/// @nodoc
abstract mixin class $TenvioMonitorAccessCopyWith<$Res>  {
  factory $TenvioMonitorAccessCopyWith(TenvioMonitorAccess value, $Res Function(TenvioMonitorAccess) _then) = _$TenvioMonitorAccessCopyWithImpl;
@useResult
$Res call({
 bool reception, bool warehouse, bool dispatch
});




}
/// @nodoc
class _$TenvioMonitorAccessCopyWithImpl<$Res>
    implements $TenvioMonitorAccessCopyWith<$Res> {
  _$TenvioMonitorAccessCopyWithImpl(this._self, this._then);

  final TenvioMonitorAccess _self;
  final $Res Function(TenvioMonitorAccess) _then;

/// Create a copy of TenvioMonitorAccess
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? reception = null,Object? warehouse = null,Object? dispatch = null,}) {
  return _then(_self.copyWith(
reception: null == reception ? _self.reception : reception // ignore: cast_nullable_to_non_nullable
as bool,warehouse: null == warehouse ? _self.warehouse : warehouse // ignore: cast_nullable_to_non_nullable
as bool,dispatch: null == dispatch ? _self.dispatch : dispatch // ignore: cast_nullable_to_non_nullable
as bool,
  ));
}

}


/// Adds pattern-matching-related methods to [TenvioMonitorAccess].
extension TenvioMonitorAccessPatterns on TenvioMonitorAccess {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioMonitorAccess value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioMonitorAccess() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioMonitorAccess value)  $default,){
final _that = this;
switch (_that) {
case _TenvioMonitorAccess():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioMonitorAccess value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioMonitorAccess() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( bool reception,  bool warehouse,  bool dispatch)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioMonitorAccess() when $default != null:
return $default(_that.reception,_that.warehouse,_that.dispatch);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( bool reception,  bool warehouse,  bool dispatch)  $default,) {final _that = this;
switch (_that) {
case _TenvioMonitorAccess():
return $default(_that.reception,_that.warehouse,_that.dispatch);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( bool reception,  bool warehouse,  bool dispatch)?  $default,) {final _that = this;
switch (_that) {
case _TenvioMonitorAccess() when $default != null:
return $default(_that.reception,_that.warehouse,_that.dispatch);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioMonitorAccess extends TenvioMonitorAccess {
  const _TenvioMonitorAccess({this.reception = false, this.warehouse = false, this.dispatch = false}): super._();
  factory _TenvioMonitorAccess.fromJson(Map<String, dynamic> json) => _$TenvioMonitorAccessFromJson(json);

/// [reception] indicates if the user can monitor the reception.
@override@JsonKey() final  bool reception;
/// [warehouse] indicates if the user can monitor the warehouse.
@override@JsonKey() final  bool warehouse;
/// [dispatch] indicates if the user can monitor the dispatch.
@override@JsonKey() final  bool dispatch;

/// Create a copy of TenvioMonitorAccess
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioMonitorAccessCopyWith<_TenvioMonitorAccess> get copyWith => __$TenvioMonitorAccessCopyWithImpl<_TenvioMonitorAccess>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioMonitorAccessToJson(this, );
}

@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is _TenvioMonitorAccess&&(identical(other.reception, reception) || other.reception == reception)&&(identical(other.warehouse, warehouse) || other.warehouse == warehouse)&&(identical(other.dispatch, dispatch) || other.dispatch == dispatch));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,reception,warehouse,dispatch);

@override
String toString() {
  return 'TenvioMonitorAccess(reception: $reception, warehouse: $warehouse, dispatch: $dispatch)';
}


}

/// @nodoc
abstract mixin class _$TenvioMonitorAccessCopyWith<$Res> implements $TenvioMonitorAccessCopyWith<$Res> {
  factory _$TenvioMonitorAccessCopyWith(_TenvioMonitorAccess value, $Res Function(_TenvioMonitorAccess) _then) = __$TenvioMonitorAccessCopyWithImpl;
@override @useResult
$Res call({
 bool reception, bool warehouse, bool dispatch
});




}
/// @nodoc
class __$TenvioMonitorAccessCopyWithImpl<$Res>
    implements _$TenvioMonitorAccessCopyWith<$Res> {
  __$TenvioMonitorAccessCopyWithImpl(this._self, this._then);

  final _TenvioMonitorAccess _self;
  final $Res Function(_TenvioMonitorAccess) _then;

/// Create a copy of TenvioMonitorAccess
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? reception = null,Object? warehouse = null,Object? dispatch = null,}) {
  return _then(_TenvioMonitorAccess(
reception: null == reception ? _self.reception : reception // ignore: cast_nullable_to_non_nullable
as bool,warehouse: null == warehouse ? _self.warehouse : warehouse // ignore: cast_nullable_to_non_nullable
as bool,dispatch: null == dispatch ? _self.dispatch : dispatch // ignore: cast_nullable_to_non_nullable
as bool,
  ));
}


}


/// @nodoc
mixin _$TenvioMonitorAccessInput {

/// [reception] indicates if the user can monitor the reception. Defaults to `false`.
 bool get reception;/// [reception] indicates if the user can monitor the reception. Defaults to `false`.
 set reception(bool value);/// [warehouse] indicates if the user can monitor the warehouse. Defaults to `false`.
 bool get warehouse;/// [warehouse] indicates if the user can monitor the warehouse. Defaults to `false`.
 set warehouse(bool value);/// [dispatch] indicates if the user can monitor the dispatch. Defaults to `false`.
 bool get dispatch;/// [dispatch] indicates if the user can monitor the dispatch. Defaults to `false`.
 set dispatch(bool value);
/// Create a copy of TenvioMonitorAccessInput
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioMonitorAccessInputCopyWith<TenvioMonitorAccessInput> get copyWith => _$TenvioMonitorAccessInputCopyWithImpl<TenvioMonitorAccessInput>(this as TenvioMonitorAccessInput, _$identity);

  /// Serializes this TenvioMonitorAccessInput to a JSON map.
  Map<String, dynamic> toJson();




@override
String toString() {
  return 'TenvioMonitorAccessInput(reception: $reception, warehouse: $warehouse, dispatch: $dispatch)';
}


}

/// @nodoc
abstract mixin class $TenvioMonitorAccessInputCopyWith<$Res>  {
  factory $TenvioMonitorAccessInputCopyWith(TenvioMonitorAccessInput value, $Res Function(TenvioMonitorAccessInput) _then) = _$TenvioMonitorAccessInputCopyWithImpl;
@useResult
$Res call({
 bool reception, bool warehouse, bool dispatch
});




}
/// @nodoc
class _$TenvioMonitorAccessInputCopyWithImpl<$Res>
    implements $TenvioMonitorAccessInputCopyWith<$Res> {
  _$TenvioMonitorAccessInputCopyWithImpl(this._self, this._then);

  final TenvioMonitorAccessInput _self;
  final $Res Function(TenvioMonitorAccessInput) _then;

/// Create a copy of TenvioMonitorAccessInput
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? reception = null,Object? warehouse = null,Object? dispatch = null,}) {
  return _then(_self.copyWith(
reception: null == reception ? _self.reception : reception // ignore: cast_nullable_to_non_nullable
as bool,warehouse: null == warehouse ? _self.warehouse : warehouse // ignore: cast_nullable_to_non_nullable
as bool,dispatch: null == dispatch ? _self.dispatch : dispatch // ignore: cast_nullable_to_non_nullable
as bool,
  ));
}

}


/// Adds pattern-matching-related methods to [TenvioMonitorAccessInput].
extension TenvioMonitorAccessInputPatterns on TenvioMonitorAccessInput {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioMonitorAccessInput value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioMonitorAccessInput() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioMonitorAccessInput value)  $default,){
final _that = this;
switch (_that) {
case _TenvioMonitorAccessInput():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioMonitorAccessInput value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioMonitorAccessInput() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( bool reception,  bool warehouse,  bool dispatch)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioMonitorAccessInput() when $default != null:
return $default(_that.reception,_that.warehouse,_that.dispatch);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( bool reception,  bool warehouse,  bool dispatch)  $default,) {final _that = this;
switch (_that) {
case _TenvioMonitorAccessInput():
return $default(_that.reception,_that.warehouse,_that.dispatch);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( bool reception,  bool warehouse,  bool dispatch)?  $default,) {final _that = this;
switch (_that) {
case _TenvioMonitorAccessInput() when $default != null:
return $default(_that.reception,_that.warehouse,_that.dispatch);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioMonitorAccessInput extends TenvioMonitorAccessInput {
   _TenvioMonitorAccessInput({this.reception = false, this.warehouse = false, this.dispatch = false}): super._();
  factory _TenvioMonitorAccessInput.fromJson(Map<String, dynamic> json) => _$TenvioMonitorAccessInputFromJson(json);

/// [reception] indicates if the user can monitor the reception. Defaults to `false`.
@override@JsonKey()  bool reception;
/// [warehouse] indicates if the user can monitor the warehouse. Defaults to `false`.
@override@JsonKey()  bool warehouse;
/// [dispatch] indicates if the user can monitor the dispatch. Defaults to `false`.
@override@JsonKey()  bool dispatch;

/// Create a copy of TenvioMonitorAccessInput
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioMonitorAccessInputCopyWith<_TenvioMonitorAccessInput> get copyWith => __$TenvioMonitorAccessInputCopyWithImpl<_TenvioMonitorAccessInput>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioMonitorAccessInputToJson(this, );
}



@override
String toString() {
  return 'TenvioMonitorAccessInput(reception: $reception, warehouse: $warehouse, dispatch: $dispatch)';
}


}

/// @nodoc
abstract mixin class _$TenvioMonitorAccessInputCopyWith<$Res> implements $TenvioMonitorAccessInputCopyWith<$Res> {
  factory _$TenvioMonitorAccessInputCopyWith(_TenvioMonitorAccessInput value, $Res Function(_TenvioMonitorAccessInput) _then) = __$TenvioMonitorAccessInputCopyWithImpl;
@override @useResult
$Res call({
 bool reception, bool warehouse, bool dispatch
});




}
/// @nodoc
class __$TenvioMonitorAccessInputCopyWithImpl<$Res>
    implements _$TenvioMonitorAccessInputCopyWith<$Res> {
  __$TenvioMonitorAccessInputCopyWithImpl(this._self, this._then);

  final _TenvioMonitorAccessInput _self;
  final $Res Function(_TenvioMonitorAccessInput) _then;

/// Create a copy of TenvioMonitorAccessInput
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? reception = null,Object? warehouse = null,Object? dispatch = null,}) {
  return _then(_TenvioMonitorAccessInput(
reception: null == reception ? _self.reception : reception // ignore: cast_nullable_to_non_nullable
as bool,warehouse: null == warehouse ? _self.warehouse : warehouse // ignore: cast_nullable_to_non_nullable
as bool,dispatch: null == dispatch ? _self.dispatch : dispatch // ignore: cast_nullable_to_non_nullable
as bool,
  ));
}


}


/// @nodoc
mixin _$TenvioOrder {

/// [id] is the unique identifier of the order.
 String get id;/// [ownerId] is the identifier of the owner of the order.
 String get ownerId;/// [warehouse] is the warehouse where the order is located.
@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? get warehouse;/// [warehouseId] is the identifier of the warehouse where the order is located.
 String? get warehouseId;/// [qrCode] is the QR code of the order, it contains the URI `tenvio://orders/:id`.
 String? get qrCode;/// [status] is the status of the order.
@JsonKey(unknownEnumValue: TenvioOrderStatus.unknown) TenvioOrderStatus get status;/// [destinationType] is the type of the destination.
@JsonKey(fromJson: _tenvioDestinationTypeFromJson) TenvioDestinationType? get destinationType;/// [destinationWarehouse] is the warehouse destination of the order.
@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? get destinationWarehouse;/// [destinationWarehouseId] is the identifier of the warehouse destination of the order.
 String? get destinationWarehouseId;/// [destinationUser] is the user destination of the order.
 User? get destinationUser;/// [destinationUserId] is the identifier of the user destination of the order.
 String? get destinationUserId;/// [destinationUnregistered] is the unregistered user destination of the order.
 TenvioUnregisteredUser? get destinationUnregistered;/// [notes] are the notes of the order.
 List<String> get notes;/// [requiresPhotos] indicates if the order requires photos every time it changes its status.
 bool? get requiresPhotos;/// [highPriority] indicates if the order is high priority.
 bool? get highPriority;/// [packers] are the users assigned to pack the order.
 List<User>? get packers;/// [packersIds] are the identifiers of the users assigned to pack the order.
 List<String>? get packersIds;/// [itemQuantities] are the quantities of matrix items requested by the order.
 List<TenvioItemQuantity>? get itemQuantities;/// [items] are the physical items included in the order.
 List<TenvioItem>? get items;/// [itemsIds] are the identifiers of the physical items included in the order.
 List<String>? get itemsIds;/// [statusPhotos] are the photos of the order grouped by the stage when they were taken.
 List<TenvioOrderPhotos>? get statusPhotos;/// [createdAt] is the date when the order was created.
@TimestampOrNullConverter() DateTime? get createdAt;/// [updatedAt] is the date when the order was last updated.
@TimestampOrNullConverter() DateTime? get updatedAt;
/// Create a copy of TenvioOrder
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioOrderCopyWith<TenvioOrder> get copyWith => _$TenvioOrderCopyWithImpl<TenvioOrder>(this as TenvioOrder, _$identity);

  /// Serializes this TenvioOrder to a JSON map.
  Map<String, dynamic> toJson();


@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is TenvioOrder&&(identical(other.id, id) || other.id == id)&&(identical(other.ownerId, ownerId) || other.ownerId == ownerId)&&(identical(other.warehouse, warehouse) || other.warehouse == warehouse)&&(identical(other.warehouseId, warehouseId) || other.warehouseId == warehouseId)&&(identical(other.qrCode, qrCode) || other.qrCode == qrCode)&&(identical(other.status, status) || other.status == status)&&(identical(other.destinationType, destinationType) || other.destinationType == destinationType)&&(identical(other.destinationWarehouse, destinationWarehouse) || other.destinationWarehouse == destinationWarehouse)&&(identical(other.destinationWarehouseId, destinationWarehouseId) || other.destinationWarehouseId == destinationWarehouseId)&&(identical(other.destinationUser, destinationUser) || other.destinationUser == destinationUser)&&(identical(other.destinationUserId, destinationUserId) || other.destinationUserId == destinationUserId)&&(identical(other.destinationUnregistered, destinationUnregistered) || other.destinationUnregistered == destinationUnregistered)&&const DeepCollectionEquality().equals(other.notes, notes)&&(identical(other.requiresPhotos, requiresPhotos) || other.requiresPhotos == requiresPhotos)&&(identical(other.highPriority, highPriority) || other.highPriority == highPriority)&&const DeepCollectionEquality().equals(other.packers, packers)&&const DeepCollectionEquality().equals(other.packersIds, packersIds)&&const DeepCollectionEquality().equals(other.itemQuantities, itemQuantities)&&const DeepCollectionEquality().equals(other.items, items)&&const DeepCollectionEquality().equals(other.itemsIds, itemsIds)&&const DeepCollectionEquality().equals(other.statusPhotos, statusPhotos)&&(identical(other.createdAt, createdAt) || other.createdAt == createdAt)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hashAll([runtimeType,id,ownerId,warehouse,warehouseId,qrCode,status,destinationType,destinationWarehouse,destinationWarehouseId,destinationUser,destinationUserId,destinationUnregistered,const DeepCollectionEquality().hash(notes),requiresPhotos,highPriority,const DeepCollectionEquality().hash(packers),const DeepCollectionEquality().hash(packersIds),const DeepCollectionEquality().hash(itemQuantities),const DeepCollectionEquality().hash(items),const DeepCollectionEquality().hash(itemsIds),const DeepCollectionEquality().hash(statusPhotos),createdAt,updatedAt]);

@override
String toString() {
  return 'TenvioOrder(id: $id, ownerId: $ownerId, warehouse: $warehouse, warehouseId: $warehouseId, qrCode: $qrCode, status: $status, destinationType: $destinationType, destinationWarehouse: $destinationWarehouse, destinationWarehouseId: $destinationWarehouseId, destinationUser: $destinationUser, destinationUserId: $destinationUserId, destinationUnregistered: $destinationUnregistered, notes: $notes, requiresPhotos: $requiresPhotos, highPriority: $highPriority, packers: $packers, packersIds: $packersIds, itemQuantities: $itemQuantities, items: $items, itemsIds: $itemsIds, statusPhotos: $statusPhotos, createdAt: $createdAt, updatedAt: $updatedAt)';
}


}

/// @nodoc
abstract mixin class $TenvioOrderCopyWith<$Res>  {
  factory $TenvioOrderCopyWith(TenvioOrder value, $Res Function(TenvioOrder) _then) = _$TenvioOrderCopyWithImpl;
@useResult
$Res call({
 String id, String ownerId,@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? warehouse, String? warehouseId, String? qrCode,@JsonKey(unknownEnumValue: TenvioOrderStatus.unknown) TenvioOrderStatus status,@JsonKey(fromJson: _tenvioDestinationTypeFromJson) TenvioDestinationType? destinationType,@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? destinationWarehouse, String? destinationWarehouseId, User? destinationUser, String? destinationUserId, TenvioUnregisteredUser? destinationUnregistered, List<String> notes, bool? requiresPhotos, bool? highPriority, List<User>? packers, List<String>? packersIds, List<TenvioItemQuantity>? itemQuantities, List<TenvioItem>? items, List<String>? itemsIds, List<TenvioOrderPhotos>? statusPhotos,@TimestampOrNullConverter() DateTime? createdAt,@TimestampOrNullConverter() DateTime? updatedAt
});


$AssetCopyWith<$Res>? get warehouse;$AssetCopyWith<$Res>? get destinationWarehouse;$UserCopyWith<$Res>? get destinationUser;$TenvioUnregisteredUserCopyWith<$Res>? get destinationUnregistered;

}
/// @nodoc
class _$TenvioOrderCopyWithImpl<$Res>
    implements $TenvioOrderCopyWith<$Res> {
  _$TenvioOrderCopyWithImpl(this._self, this._then);

  final TenvioOrder _self;
  final $Res Function(TenvioOrder) _then;

/// Create a copy of TenvioOrder
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? id = null,Object? ownerId = null,Object? warehouse = freezed,Object? warehouseId = freezed,Object? qrCode = freezed,Object? status = null,Object? destinationType = freezed,Object? destinationWarehouse = freezed,Object? destinationWarehouseId = freezed,Object? destinationUser = freezed,Object? destinationUserId = freezed,Object? destinationUnregistered = freezed,Object? notes = null,Object? requiresPhotos = freezed,Object? highPriority = freezed,Object? packers = freezed,Object? packersIds = freezed,Object? itemQuantities = freezed,Object? items = freezed,Object? itemsIds = freezed,Object? statusPhotos = freezed,Object? createdAt = freezed,Object? updatedAt = freezed,}) {
  return _then(_self.copyWith(
id: null == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String,ownerId: null == ownerId ? _self.ownerId : ownerId // ignore: cast_nullable_to_non_nullable
as String,warehouse: freezed == warehouse ? _self.warehouse : warehouse // ignore: cast_nullable_to_non_nullable
as Asset?,warehouseId: freezed == warehouseId ? _self.warehouseId : warehouseId // ignore: cast_nullable_to_non_nullable
as String?,qrCode: freezed == qrCode ? _self.qrCode : qrCode // ignore: cast_nullable_to_non_nullable
as String?,status: null == status ? _self.status : status // ignore: cast_nullable_to_non_nullable
as TenvioOrderStatus,destinationType: freezed == destinationType ? _self.destinationType : destinationType // ignore: cast_nullable_to_non_nullable
as TenvioDestinationType?,destinationWarehouse: freezed == destinationWarehouse ? _self.destinationWarehouse : destinationWarehouse // ignore: cast_nullable_to_non_nullable
as Asset?,destinationWarehouseId: freezed == destinationWarehouseId ? _self.destinationWarehouseId : destinationWarehouseId // ignore: cast_nullable_to_non_nullable
as String?,destinationUser: freezed == destinationUser ? _self.destinationUser : destinationUser // ignore: cast_nullable_to_non_nullable
as User?,destinationUserId: freezed == destinationUserId ? _self.destinationUserId : destinationUserId // ignore: cast_nullable_to_non_nullable
as String?,destinationUnregistered: freezed == destinationUnregistered ? _self.destinationUnregistered : destinationUnregistered // ignore: cast_nullable_to_non_nullable
as TenvioUnregisteredUser?,notes: null == notes ? _self.notes : notes // ignore: cast_nullable_to_non_nullable
as List<String>,requiresPhotos: freezed == requiresPhotos ? _self.requiresPhotos : requiresPhotos // ignore: cast_nullable_to_non_nullable
as bool?,highPriority: freezed == highPriority ? _self.highPriority : highPriority // ignore: cast_nullable_to_non_nullable
as bool?,packers: freezed == packers ? _self.packers : packers // ignore: cast_nullable_to_non_nullable
as List<User>?,packersIds: freezed == packersIds ? _self.packersIds : packersIds // ignore: cast_nullable_to_non_nullable
as List<String>?,itemQuantities: freezed == itemQuantities ? _self.itemQuantities : itemQuantities // ignore: cast_nullable_to_non_nullable
as List<TenvioItemQuantity>?,items: freezed == items ? _self.items : items // ignore: cast_nullable_to_non_nullable
as List<TenvioItem>?,itemsIds: freezed == itemsIds ? _self.itemsIds : itemsIds // ignore: cast_nullable_to_non_nullable
as List<String>?,statusPhotos: freezed == statusPhotos ? _self.statusPhotos : statusPhotos // ignore: cast_nullable_to_non_nullable
as List<TenvioOrderPhotos>?,createdAt: freezed == createdAt ? _self.createdAt : createdAt // ignore: cast_nullable_to_non_nullable
as DateTime?,updatedAt: freezed == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime?,
  ));
}
/// Create a copy of TenvioOrder
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$AssetCopyWith<$Res>? get warehouse {
    if (_self.warehouse == null) {
    return null;
  }

  return $AssetCopyWith<$Res>(_self.warehouse!, (value) {
    return _then(_self.copyWith(warehouse: value));
  });
}/// Create a copy of TenvioOrder
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$AssetCopyWith<$Res>? get destinationWarehouse {
    if (_self.destinationWarehouse == null) {
    return null;
  }

  return $AssetCopyWith<$Res>(_self.destinationWarehouse!, (value) {
    return _then(_self.copyWith(destinationWarehouse: value));
  });
}/// Create a copy of TenvioOrder
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$UserCopyWith<$Res>? get destinationUser {
    if (_self.destinationUser == null) {
    return null;
  }

  return $UserCopyWith<$Res>(_self.destinationUser!, (value) {
    return _then(_self.copyWith(destinationUser: value));
  });
}/// Create a copy of TenvioOrder
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioUnregisteredUserCopyWith<$Res>? get destinationUnregistered {
    if (_self.destinationUnregistered == null) {
    return null;
  }

  return $TenvioUnregisteredUserCopyWith<$Res>(_self.destinationUnregistered!, (value) {
    return _then(_self.copyWith(destinationUnregistered: value));
  });
}
}


/// Adds pattern-matching-related methods to [TenvioOrder].
extension TenvioOrderPatterns on TenvioOrder {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioOrder value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioOrder() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioOrder value)  $default,){
final _that = this;
switch (_that) {
case _TenvioOrder():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioOrder value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioOrder() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String id,  String ownerId, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? warehouse,  String? warehouseId,  String? qrCode, @JsonKey(unknownEnumValue: TenvioOrderStatus.unknown)  TenvioOrderStatus status, @JsonKey(fromJson: _tenvioDestinationTypeFromJson)  TenvioDestinationType? destinationType, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? destinationWarehouse,  String? destinationWarehouseId,  User? destinationUser,  String? destinationUserId,  TenvioUnregisteredUser? destinationUnregistered,  List<String> notes,  bool? requiresPhotos,  bool? highPriority,  List<User>? packers,  List<String>? packersIds,  List<TenvioItemQuantity>? itemQuantities,  List<TenvioItem>? items,  List<String>? itemsIds,  List<TenvioOrderPhotos>? statusPhotos, @TimestampOrNullConverter()  DateTime? createdAt, @TimestampOrNullConverter()  DateTime? updatedAt)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioOrder() when $default != null:
return $default(_that.id,_that.ownerId,_that.warehouse,_that.warehouseId,_that.qrCode,_that.status,_that.destinationType,_that.destinationWarehouse,_that.destinationWarehouseId,_that.destinationUser,_that.destinationUserId,_that.destinationUnregistered,_that.notes,_that.requiresPhotos,_that.highPriority,_that.packers,_that.packersIds,_that.itemQuantities,_that.items,_that.itemsIds,_that.statusPhotos,_that.createdAt,_that.updatedAt);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String id,  String ownerId, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? warehouse,  String? warehouseId,  String? qrCode, @JsonKey(unknownEnumValue: TenvioOrderStatus.unknown)  TenvioOrderStatus status, @JsonKey(fromJson: _tenvioDestinationTypeFromJson)  TenvioDestinationType? destinationType, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? destinationWarehouse,  String? destinationWarehouseId,  User? destinationUser,  String? destinationUserId,  TenvioUnregisteredUser? destinationUnregistered,  List<String> notes,  bool? requiresPhotos,  bool? highPriority,  List<User>? packers,  List<String>? packersIds,  List<TenvioItemQuantity>? itemQuantities,  List<TenvioItem>? items,  List<String>? itemsIds,  List<TenvioOrderPhotos>? statusPhotos, @TimestampOrNullConverter()  DateTime? createdAt, @TimestampOrNullConverter()  DateTime? updatedAt)  $default,) {final _that = this;
switch (_that) {
case _TenvioOrder():
return $default(_that.id,_that.ownerId,_that.warehouse,_that.warehouseId,_that.qrCode,_that.status,_that.destinationType,_that.destinationWarehouse,_that.destinationWarehouseId,_that.destinationUser,_that.destinationUserId,_that.destinationUnregistered,_that.notes,_that.requiresPhotos,_that.highPriority,_that.packers,_that.packersIds,_that.itemQuantities,_that.items,_that.itemsIds,_that.statusPhotos,_that.createdAt,_that.updatedAt);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String id,  String ownerId, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? warehouse,  String? warehouseId,  String? qrCode, @JsonKey(unknownEnumValue: TenvioOrderStatus.unknown)  TenvioOrderStatus status, @JsonKey(fromJson: _tenvioDestinationTypeFromJson)  TenvioDestinationType? destinationType, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? destinationWarehouse,  String? destinationWarehouseId,  User? destinationUser,  String? destinationUserId,  TenvioUnregisteredUser? destinationUnregistered,  List<String> notes,  bool? requiresPhotos,  bool? highPriority,  List<User>? packers,  List<String>? packersIds,  List<TenvioItemQuantity>? itemQuantities,  List<TenvioItem>? items,  List<String>? itemsIds,  List<TenvioOrderPhotos>? statusPhotos, @TimestampOrNullConverter()  DateTime? createdAt, @TimestampOrNullConverter()  DateTime? updatedAt)?  $default,) {final _that = this;
switch (_that) {
case _TenvioOrder() when $default != null:
return $default(_that.id,_that.ownerId,_that.warehouse,_that.warehouseId,_that.qrCode,_that.status,_that.destinationType,_that.destinationWarehouse,_that.destinationWarehouseId,_that.destinationUser,_that.destinationUserId,_that.destinationUnregistered,_that.notes,_that.requiresPhotos,_that.highPriority,_that.packers,_that.packersIds,_that.itemQuantities,_that.items,_that.itemsIds,_that.statusPhotos,_that.createdAt,_that.updatedAt);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioOrder extends TenvioOrder {
  const _TenvioOrder({required this.id, required this.ownerId, @JsonKey(fromJson: _tenvioWarehouseFromJson) this.warehouse, this.warehouseId, this.qrCode, @JsonKey(unknownEnumValue: TenvioOrderStatus.unknown) required this.status, @JsonKey(fromJson: _tenvioDestinationTypeFromJson) this.destinationType, @JsonKey(fromJson: _tenvioWarehouseFromJson) this.destinationWarehouse, this.destinationWarehouseId, this.destinationUser, this.destinationUserId, this.destinationUnregistered, this.notes = const [], this.requiresPhotos, this.highPriority, this.packers, this.packersIds, this.itemQuantities, this.items, this.itemsIds, this.statusPhotos, @TimestampOrNullConverter() this.createdAt, @TimestampOrNullConverter() this.updatedAt}): super._();
  factory _TenvioOrder.fromJson(Map<String, dynamic> json) => _$TenvioOrderFromJson(json);

/// [id] is the unique identifier of the order.
@override final  String id;
/// [ownerId] is the identifier of the owner of the order.
@override final  String ownerId;
/// [warehouse] is the warehouse where the order is located.
@override@JsonKey(fromJson: _tenvioWarehouseFromJson) final  Asset? warehouse;
/// [warehouseId] is the identifier of the warehouse where the order is located.
@override final  String? warehouseId;
/// [qrCode] is the QR code of the order, it contains the URI `tenvio://orders/:id`.
@override final  String? qrCode;
/// [status] is the status of the order.
@override@JsonKey(unknownEnumValue: TenvioOrderStatus.unknown) final  TenvioOrderStatus status;
/// [destinationType] is the type of the destination.
@override@JsonKey(fromJson: _tenvioDestinationTypeFromJson) final  TenvioDestinationType? destinationType;
/// [destinationWarehouse] is the warehouse destination of the order.
@override@JsonKey(fromJson: _tenvioWarehouseFromJson) final  Asset? destinationWarehouse;
/// [destinationWarehouseId] is the identifier of the warehouse destination of the order.
@override final  String? destinationWarehouseId;
/// [destinationUser] is the user destination of the order.
@override final  User? destinationUser;
/// [destinationUserId] is the identifier of the user destination of the order.
@override final  String? destinationUserId;
/// [destinationUnregistered] is the unregistered user destination of the order.
@override final  TenvioUnregisteredUser? destinationUnregistered;
/// [notes] are the notes of the order.
@override@JsonKey() final  List<String> notes;
/// [requiresPhotos] indicates if the order requires photos every time it changes its status.
@override final  bool? requiresPhotos;
/// [highPriority] indicates if the order is high priority.
@override final  bool? highPriority;
/// [packers] are the users assigned to pack the order.
@override final  List<User>? packers;
/// [packersIds] are the identifiers of the users assigned to pack the order.
@override final  List<String>? packersIds;
/// [itemQuantities] are the quantities of matrix items requested by the order.
@override final  List<TenvioItemQuantity>? itemQuantities;
/// [items] are the physical items included in the order.
@override final  List<TenvioItem>? items;
/// [itemsIds] are the identifiers of the physical items included in the order.
@override final  List<String>? itemsIds;
/// [statusPhotos] are the photos of the order grouped by the stage when they were taken.
@override final  List<TenvioOrderPhotos>? statusPhotos;
/// [createdAt] is the date when the order was created.
@override@TimestampOrNullConverter() final  DateTime? createdAt;
/// [updatedAt] is the date when the order was last updated.
@override@TimestampOrNullConverter() final  DateTime? updatedAt;

/// Create a copy of TenvioOrder
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioOrderCopyWith<_TenvioOrder> get copyWith => __$TenvioOrderCopyWithImpl<_TenvioOrder>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioOrderToJson(this, );
}

@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is _TenvioOrder&&(identical(other.id, id) || other.id == id)&&(identical(other.ownerId, ownerId) || other.ownerId == ownerId)&&(identical(other.warehouse, warehouse) || other.warehouse == warehouse)&&(identical(other.warehouseId, warehouseId) || other.warehouseId == warehouseId)&&(identical(other.qrCode, qrCode) || other.qrCode == qrCode)&&(identical(other.status, status) || other.status == status)&&(identical(other.destinationType, destinationType) || other.destinationType == destinationType)&&(identical(other.destinationWarehouse, destinationWarehouse) || other.destinationWarehouse == destinationWarehouse)&&(identical(other.destinationWarehouseId, destinationWarehouseId) || other.destinationWarehouseId == destinationWarehouseId)&&(identical(other.destinationUser, destinationUser) || other.destinationUser == destinationUser)&&(identical(other.destinationUserId, destinationUserId) || other.destinationUserId == destinationUserId)&&(identical(other.destinationUnregistered, destinationUnregistered) || other.destinationUnregistered == destinationUnregistered)&&const DeepCollectionEquality().equals(other.notes, notes)&&(identical(other.requiresPhotos, requiresPhotos) || other.requiresPhotos == requiresPhotos)&&(identical(other.highPriority, highPriority) || other.highPriority == highPriority)&&const DeepCollectionEquality().equals(other.packers, packers)&&const DeepCollectionEquality().equals(other.packersIds, packersIds)&&const DeepCollectionEquality().equals(other.itemQuantities, itemQuantities)&&const DeepCollectionEquality().equals(other.items, items)&&const DeepCollectionEquality().equals(other.itemsIds, itemsIds)&&const DeepCollectionEquality().equals(other.statusPhotos, statusPhotos)&&(identical(other.createdAt, createdAt) || other.createdAt == createdAt)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hashAll([runtimeType,id,ownerId,warehouse,warehouseId,qrCode,status,destinationType,destinationWarehouse,destinationWarehouseId,destinationUser,destinationUserId,destinationUnregistered,const DeepCollectionEquality().hash(notes),requiresPhotos,highPriority,const DeepCollectionEquality().hash(packers),const DeepCollectionEquality().hash(packersIds),const DeepCollectionEquality().hash(itemQuantities),const DeepCollectionEquality().hash(items),const DeepCollectionEquality().hash(itemsIds),const DeepCollectionEquality().hash(statusPhotos),createdAt,updatedAt]);

@override
String toString() {
  return 'TenvioOrder(id: $id, ownerId: $ownerId, warehouse: $warehouse, warehouseId: $warehouseId, qrCode: $qrCode, status: $status, destinationType: $destinationType, destinationWarehouse: $destinationWarehouse, destinationWarehouseId: $destinationWarehouseId, destinationUser: $destinationUser, destinationUserId: $destinationUserId, destinationUnregistered: $destinationUnregistered, notes: $notes, requiresPhotos: $requiresPhotos, highPriority: $highPriority, packers: $packers, packersIds: $packersIds, itemQuantities: $itemQuantities, items: $items, itemsIds: $itemsIds, statusPhotos: $statusPhotos, createdAt: $createdAt, updatedAt: $updatedAt)';
}


}

/// @nodoc
abstract mixin class _$TenvioOrderCopyWith<$Res> implements $TenvioOrderCopyWith<$Res> {
  factory _$TenvioOrderCopyWith(_TenvioOrder value, $Res Function(_TenvioOrder) _then) = __$TenvioOrderCopyWithImpl;
@override @useResult
$Res call({
 String id, String ownerId,@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? warehouse, String? warehouseId, String? qrCode,@JsonKey(unknownEnumValue: TenvioOrderStatus.unknown) TenvioOrderStatus status,@JsonKey(fromJson: _tenvioDestinationTypeFromJson) TenvioDestinationType? destinationType,@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? destinationWarehouse, String? destinationWarehouseId, User? destinationUser, String? destinationUserId, TenvioUnregisteredUser? destinationUnregistered, List<String> notes, bool? requiresPhotos, bool? highPriority, List<User>? packers, List<String>? packersIds, List<TenvioItemQuantity>? itemQuantities, List<TenvioItem>? items, List<String>? itemsIds, List<TenvioOrderPhotos>? statusPhotos,@TimestampOrNullConverter() DateTime? createdAt,@TimestampOrNullConverter() DateTime? updatedAt
});


@override $AssetCopyWith<$Res>? get warehouse;@override $AssetCopyWith<$Res>? get destinationWarehouse;@override $UserCopyWith<$Res>? get destinationUser;@override $TenvioUnregisteredUserCopyWith<$Res>? get destinationUnregistered;

}
/// @nodoc
class __$TenvioOrderCopyWithImpl<$Res>
    implements _$TenvioOrderCopyWith<$Res> {
  __$TenvioOrderCopyWithImpl(this._self, this._then);

  final _TenvioOrder _self;
  final $Res Function(_TenvioOrder) _then;

/// Create a copy of TenvioOrder
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? id = null,Object? ownerId = null,Object? warehouse = freezed,Object? warehouseId = freezed,Object? qrCode = freezed,Object? status = null,Object? destinationType = freezed,Object? destinationWarehouse = freezed,Object? destinationWarehouseId = freezed,Object? destinationUser = freezed,Object? destinationUserId = freezed,Object? destinationUnregistered = freezed,Object? notes = null,Object? requiresPhotos = freezed,Object? highPriority = freezed,Object? packers = freezed,Object? packersIds = freezed,Object? itemQuantities = freezed,Object? items = freezed,Object? itemsIds = freezed,Object? statusPhotos = freezed,Object? createdAt = freezed,Object? updatedAt = freezed,}) {
  return _then(_TenvioOrder(
id: null == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String,ownerId: null == ownerId ? _self.ownerId : ownerId // ignore: cast_nullable_to_non_nullable
as String,warehouse: freezed == warehouse ? _self.warehouse : warehouse // ignore: cast_nullable_to_non_nullable
as Asset?,warehouseId: freezed == warehouseId ? _self.warehouseId : warehouseId // ignore: cast_nullable_to_non_nullable
as String?,qrCode: freezed == qrCode ? _self.qrCode : qrCode // ignore: cast_nullable_to_non_nullable
as String?,status: null == status ? _self.status : status // ignore: cast_nullable_to_non_nullable
as TenvioOrderStatus,destinationType: freezed == destinationType ? _self.destinationType : destinationType // ignore: cast_nullable_to_non_nullable
as TenvioDestinationType?,destinationWarehouse: freezed == destinationWarehouse ? _self.destinationWarehouse : destinationWarehouse // ignore: cast_nullable_to_non_nullable
as Asset?,destinationWarehouseId: freezed == destinationWarehouseId ? _self.destinationWarehouseId : destinationWarehouseId // ignore: cast_nullable_to_non_nullable
as String?,destinationUser: freezed == destinationUser ? _self.destinationUser : destinationUser // ignore: cast_nullable_to_non_nullable
as User?,destinationUserId: freezed == destinationUserId ? _self.destinationUserId : destinationUserId // ignore: cast_nullable_to_non_nullable
as String?,destinationUnregistered: freezed == destinationUnregistered ? _self.destinationUnregistered : destinationUnregistered // ignore: cast_nullable_to_non_nullable
as TenvioUnregisteredUser?,notes: null == notes ? _self.notes : notes // ignore: cast_nullable_to_non_nullable
as List<String>,requiresPhotos: freezed == requiresPhotos ? _self.requiresPhotos : requiresPhotos // ignore: cast_nullable_to_non_nullable
as bool?,highPriority: freezed == highPriority ? _self.highPriority : highPriority // ignore: cast_nullable_to_non_nullable
as bool?,packers: freezed == packers ? _self.packers : packers // ignore: cast_nullable_to_non_nullable
as List<User>?,packersIds: freezed == packersIds ? _self.packersIds : packersIds // ignore: cast_nullable_to_non_nullable
as List<String>?,itemQuantities: freezed == itemQuantities ? _self.itemQuantities : itemQuantities // ignore: cast_nullable_to_non_nullable
as List<TenvioItemQuantity>?,items: freezed == items ? _self.items : items // ignore: cast_nullable_to_non_nullable
as List<TenvioItem>?,itemsIds: freezed == itemsIds ? _self.itemsIds : itemsIds // ignore: cast_nullable_to_non_nullable
as List<String>?,statusPhotos: freezed == statusPhotos ? _self.statusPhotos : statusPhotos // ignore: cast_nullable_to_non_nullable
as List<TenvioOrderPhotos>?,createdAt: freezed == createdAt ? _self.createdAt : createdAt // ignore: cast_nullable_to_non_nullable
as DateTime?,updatedAt: freezed == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime?,
  ));
}

/// Create a copy of TenvioOrder
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$AssetCopyWith<$Res>? get warehouse {
    if (_self.warehouse == null) {
    return null;
  }

  return $AssetCopyWith<$Res>(_self.warehouse!, (value) {
    return _then(_self.copyWith(warehouse: value));
  });
}/// Create a copy of TenvioOrder
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$AssetCopyWith<$Res>? get destinationWarehouse {
    if (_self.destinationWarehouse == null) {
    return null;
  }

  return $AssetCopyWith<$Res>(_self.destinationWarehouse!, (value) {
    return _then(_self.copyWith(destinationWarehouse: value));
  });
}/// Create a copy of TenvioOrder
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$UserCopyWith<$Res>? get destinationUser {
    if (_self.destinationUser == null) {
    return null;
  }

  return $UserCopyWith<$Res>(_self.destinationUser!, (value) {
    return _then(_self.copyWith(destinationUser: value));
  });
}/// Create a copy of TenvioOrder
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioUnregisteredUserCopyWith<$Res>? get destinationUnregistered {
    if (_self.destinationUnregistered == null) {
    return null;
  }

  return $TenvioUnregisteredUserCopyWith<$Res>(_self.destinationUnregistered!, (value) {
    return _then(_self.copyWith(destinationUnregistered: value));
  });
}
}


/// @nodoc
mixin _$TenvioOrderInput {

/// [id] is the unique identifier of the order. The backend requires it to save (see [TenvioOrder.initialize]).
 String? get id;/// [id] is the unique identifier of the order. The backend requires it to save (see [TenvioOrder.initialize]).
 set id(String? value);/// [warehouseId] is the identifier of the warehouse where the order is located. The backend requires it.
 String? get warehouseId;/// [warehouseId] is the identifier of the warehouse where the order is located. The backend requires it.
 set warehouseId(String? value);/// [status] is the status of the order. Defaults to [TenvioOrderStatus.draft].
@JsonKey(unknownEnumValue: TenvioOrderStatus.unknown, includeIfNull: false, toJson: _tenvioOrderStatusToWire) TenvioOrderStatus get status;/// [status] is the status of the order. Defaults to [TenvioOrderStatus.draft].
@JsonKey(unknownEnumValue: TenvioOrderStatus.unknown, includeIfNull: false, toJson: _tenvioOrderStatusToWire) set status(TenvioOrderStatus value);/// [destinationType] is the type of the destination.
@JsonKey(fromJson: _tenvioDestinationTypeFromJson) TenvioDestinationType? get destinationType;/// [destinationType] is the type of the destination.
@JsonKey(fromJson: _tenvioDestinationTypeFromJson) set destinationType(TenvioDestinationType? value);/// [destinationWarehouseId] is the identifier of the warehouse destination of the order.
 String? get destinationWarehouseId;/// [destinationWarehouseId] is the identifier of the warehouse destination of the order.
 set destinationWarehouseId(String? value);/// [destinationUserId] is the identifier of the user destination of the order.
 String? get destinationUserId;/// [destinationUserId] is the identifier of the user destination of the order.
 set destinationUserId(String? value);/// [destinationUnregistered] is the unregistered user destination of the order.
 TenvioUnregisteredUserInput? get destinationUnregistered;/// [destinationUnregistered] is the unregistered user destination of the order.
 set destinationUnregistered(TenvioUnregisteredUserInput? value);/// [notes] are the notes of the order. Defaults to an empty list.
 List<String> get notes;/// [notes] are the notes of the order. Defaults to an empty list.
 set notes(List<String> value);/// [requiresPhotos] indicates if the order requires photos every time it changes its status. Defaults to `false`.
 bool get requiresPhotos;/// [requiresPhotos] indicates if the order requires photos every time it changes its status. Defaults to `false`.
 set requiresPhotos(bool value);/// [highPriority] indicates if the order is high priority. Defaults to `false`.
 bool get highPriority;/// [highPriority] indicates if the order is high priority. Defaults to `false`.
 set highPriority(bool value);/// [packersIds] are the identifiers of the users that pack the order. Defaults to an empty list.
 List<String> get packersIds;/// [packersIds] are the identifiers of the users that pack the order. Defaults to an empty list.
 set packersIds(List<String> value);/// [itemQuantities] are the quantities of matrix items requested by the order. Defaults to an empty list.
 List<TenvioItemQuantityInput> get itemQuantities;/// [itemQuantities] are the quantities of matrix items requested by the order. Defaults to an empty list.
 set itemQuantities(List<TenvioItemQuantityInput> value);
/// Create a copy of TenvioOrderInput
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioOrderInputCopyWith<TenvioOrderInput> get copyWith => _$TenvioOrderInputCopyWithImpl<TenvioOrderInput>(this as TenvioOrderInput, _$identity);

  /// Serializes this TenvioOrderInput to a JSON map.
  Map<String, dynamic> toJson();




@override
String toString() {
  return 'TenvioOrderInput(id: $id, warehouseId: $warehouseId, status: $status, destinationType: $destinationType, destinationWarehouseId: $destinationWarehouseId, destinationUserId: $destinationUserId, destinationUnregistered: $destinationUnregistered, notes: $notes, requiresPhotos: $requiresPhotos, highPriority: $highPriority, packersIds: $packersIds, itemQuantities: $itemQuantities)';
}


}

/// @nodoc
abstract mixin class $TenvioOrderInputCopyWith<$Res>  {
  factory $TenvioOrderInputCopyWith(TenvioOrderInput value, $Res Function(TenvioOrderInput) _then) = _$TenvioOrderInputCopyWithImpl;
@useResult
$Res call({
 String? id, String? warehouseId,@JsonKey(unknownEnumValue: TenvioOrderStatus.unknown, includeIfNull: false, toJson: _tenvioOrderStatusToWire) TenvioOrderStatus status,@JsonKey(fromJson: _tenvioDestinationTypeFromJson) TenvioDestinationType? destinationType, String? destinationWarehouseId, String? destinationUserId, TenvioUnregisteredUserInput? destinationUnregistered, List<String> notes, bool requiresPhotos, bool highPriority, List<String> packersIds, List<TenvioItemQuantityInput> itemQuantities
});


$TenvioUnregisteredUserInputCopyWith<$Res>? get destinationUnregistered;

}
/// @nodoc
class _$TenvioOrderInputCopyWithImpl<$Res>
    implements $TenvioOrderInputCopyWith<$Res> {
  _$TenvioOrderInputCopyWithImpl(this._self, this._then);

  final TenvioOrderInput _self;
  final $Res Function(TenvioOrderInput) _then;

/// Create a copy of TenvioOrderInput
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? id = freezed,Object? warehouseId = freezed,Object? status = null,Object? destinationType = freezed,Object? destinationWarehouseId = freezed,Object? destinationUserId = freezed,Object? destinationUnregistered = freezed,Object? notes = null,Object? requiresPhotos = null,Object? highPriority = null,Object? packersIds = null,Object? itemQuantities = null,}) {
  return _then(_self.copyWith(
id: freezed == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String?,warehouseId: freezed == warehouseId ? _self.warehouseId : warehouseId // ignore: cast_nullable_to_non_nullable
as String?,status: null == status ? _self.status : status // ignore: cast_nullable_to_non_nullable
as TenvioOrderStatus,destinationType: freezed == destinationType ? _self.destinationType : destinationType // ignore: cast_nullable_to_non_nullable
as TenvioDestinationType?,destinationWarehouseId: freezed == destinationWarehouseId ? _self.destinationWarehouseId : destinationWarehouseId // ignore: cast_nullable_to_non_nullable
as String?,destinationUserId: freezed == destinationUserId ? _self.destinationUserId : destinationUserId // ignore: cast_nullable_to_non_nullable
as String?,destinationUnregistered: freezed == destinationUnregistered ? _self.destinationUnregistered : destinationUnregistered // ignore: cast_nullable_to_non_nullable
as TenvioUnregisteredUserInput?,notes: null == notes ? _self.notes : notes // ignore: cast_nullable_to_non_nullable
as List<String>,requiresPhotos: null == requiresPhotos ? _self.requiresPhotos : requiresPhotos // ignore: cast_nullable_to_non_nullable
as bool,highPriority: null == highPriority ? _self.highPriority : highPriority // ignore: cast_nullable_to_non_nullable
as bool,packersIds: null == packersIds ? _self.packersIds : packersIds // ignore: cast_nullable_to_non_nullable
as List<String>,itemQuantities: null == itemQuantities ? _self.itemQuantities : itemQuantities // ignore: cast_nullable_to_non_nullable
as List<TenvioItemQuantityInput>,
  ));
}
/// Create a copy of TenvioOrderInput
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioUnregisteredUserInputCopyWith<$Res>? get destinationUnregistered {
    if (_self.destinationUnregistered == null) {
    return null;
  }

  return $TenvioUnregisteredUserInputCopyWith<$Res>(_self.destinationUnregistered!, (value) {
    return _then(_self.copyWith(destinationUnregistered: value));
  });
}
}


/// Adds pattern-matching-related methods to [TenvioOrderInput].
extension TenvioOrderInputPatterns on TenvioOrderInput {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioOrderInput value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioOrderInput() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioOrderInput value)  $default,){
final _that = this;
switch (_that) {
case _TenvioOrderInput():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioOrderInput value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioOrderInput() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String? id,  String? warehouseId, @JsonKey(unknownEnumValue: TenvioOrderStatus.unknown, includeIfNull: false, toJson: _tenvioOrderStatusToWire)  TenvioOrderStatus status, @JsonKey(fromJson: _tenvioDestinationTypeFromJson)  TenvioDestinationType? destinationType,  String? destinationWarehouseId,  String? destinationUserId,  TenvioUnregisteredUserInput? destinationUnregistered,  List<String> notes,  bool requiresPhotos,  bool highPriority,  List<String> packersIds,  List<TenvioItemQuantityInput> itemQuantities)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioOrderInput() when $default != null:
return $default(_that.id,_that.warehouseId,_that.status,_that.destinationType,_that.destinationWarehouseId,_that.destinationUserId,_that.destinationUnregistered,_that.notes,_that.requiresPhotos,_that.highPriority,_that.packersIds,_that.itemQuantities);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String? id,  String? warehouseId, @JsonKey(unknownEnumValue: TenvioOrderStatus.unknown, includeIfNull: false, toJson: _tenvioOrderStatusToWire)  TenvioOrderStatus status, @JsonKey(fromJson: _tenvioDestinationTypeFromJson)  TenvioDestinationType? destinationType,  String? destinationWarehouseId,  String? destinationUserId,  TenvioUnregisteredUserInput? destinationUnregistered,  List<String> notes,  bool requiresPhotos,  bool highPriority,  List<String> packersIds,  List<TenvioItemQuantityInput> itemQuantities)  $default,) {final _that = this;
switch (_that) {
case _TenvioOrderInput():
return $default(_that.id,_that.warehouseId,_that.status,_that.destinationType,_that.destinationWarehouseId,_that.destinationUserId,_that.destinationUnregistered,_that.notes,_that.requiresPhotos,_that.highPriority,_that.packersIds,_that.itemQuantities);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String? id,  String? warehouseId, @JsonKey(unknownEnumValue: TenvioOrderStatus.unknown, includeIfNull: false, toJson: _tenvioOrderStatusToWire)  TenvioOrderStatus status, @JsonKey(fromJson: _tenvioDestinationTypeFromJson)  TenvioDestinationType? destinationType,  String? destinationWarehouseId,  String? destinationUserId,  TenvioUnregisteredUserInput? destinationUnregistered,  List<String> notes,  bool requiresPhotos,  bool highPriority,  List<String> packersIds,  List<TenvioItemQuantityInput> itemQuantities)?  $default,) {final _that = this;
switch (_that) {
case _TenvioOrderInput() when $default != null:
return $default(_that.id,_that.warehouseId,_that.status,_that.destinationType,_that.destinationWarehouseId,_that.destinationUserId,_that.destinationUnregistered,_that.notes,_that.requiresPhotos,_that.highPriority,_that.packersIds,_that.itemQuantities);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioOrderInput extends TenvioOrderInput {
   _TenvioOrderInput({this.id, this.warehouseId, @JsonKey(unknownEnumValue: TenvioOrderStatus.unknown, includeIfNull: false, toJson: _tenvioOrderStatusToWire) this.status = TenvioOrderStatus.draft, @JsonKey(fromJson: _tenvioDestinationTypeFromJson) this.destinationType, this.destinationWarehouseId, this.destinationUserId, this.destinationUnregistered, this.notes = const [], this.requiresPhotos = false, this.highPriority = false, this.packersIds = const [], this.itemQuantities = const []}): super._();
  factory _TenvioOrderInput.fromJson(Map<String, dynamic> json) => _$TenvioOrderInputFromJson(json);

/// [id] is the unique identifier of the order. The backend requires it to save (see [TenvioOrder.initialize]).
@override  String? id;
/// [warehouseId] is the identifier of the warehouse where the order is located. The backend requires it.
@override  String? warehouseId;
/// [status] is the status of the order. Defaults to [TenvioOrderStatus.draft].
@override@JsonKey(unknownEnumValue: TenvioOrderStatus.unknown, includeIfNull: false, toJson: _tenvioOrderStatusToWire)  TenvioOrderStatus status;
/// [destinationType] is the type of the destination.
@override@JsonKey(fromJson: _tenvioDestinationTypeFromJson)  TenvioDestinationType? destinationType;
/// [destinationWarehouseId] is the identifier of the warehouse destination of the order.
@override  String? destinationWarehouseId;
/// [destinationUserId] is the identifier of the user destination of the order.
@override  String? destinationUserId;
/// [destinationUnregistered] is the unregistered user destination of the order.
@override  TenvioUnregisteredUserInput? destinationUnregistered;
/// [notes] are the notes of the order. Defaults to an empty list.
@override@JsonKey()  List<String> notes;
/// [requiresPhotos] indicates if the order requires photos every time it changes its status. Defaults to `false`.
@override@JsonKey()  bool requiresPhotos;
/// [highPriority] indicates if the order is high priority. Defaults to `false`.
@override@JsonKey()  bool highPriority;
/// [packersIds] are the identifiers of the users that pack the order. Defaults to an empty list.
@override@JsonKey()  List<String> packersIds;
/// [itemQuantities] are the quantities of matrix items requested by the order. Defaults to an empty list.
@override@JsonKey()  List<TenvioItemQuantityInput> itemQuantities;

/// Create a copy of TenvioOrderInput
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioOrderInputCopyWith<_TenvioOrderInput> get copyWith => __$TenvioOrderInputCopyWithImpl<_TenvioOrderInput>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioOrderInputToJson(this, );
}



@override
String toString() {
  return 'TenvioOrderInput(id: $id, warehouseId: $warehouseId, status: $status, destinationType: $destinationType, destinationWarehouseId: $destinationWarehouseId, destinationUserId: $destinationUserId, destinationUnregistered: $destinationUnregistered, notes: $notes, requiresPhotos: $requiresPhotos, highPriority: $highPriority, packersIds: $packersIds, itemQuantities: $itemQuantities)';
}


}

/// @nodoc
abstract mixin class _$TenvioOrderInputCopyWith<$Res> implements $TenvioOrderInputCopyWith<$Res> {
  factory _$TenvioOrderInputCopyWith(_TenvioOrderInput value, $Res Function(_TenvioOrderInput) _then) = __$TenvioOrderInputCopyWithImpl;
@override @useResult
$Res call({
 String? id, String? warehouseId,@JsonKey(unknownEnumValue: TenvioOrderStatus.unknown, includeIfNull: false, toJson: _tenvioOrderStatusToWire) TenvioOrderStatus status,@JsonKey(fromJson: _tenvioDestinationTypeFromJson) TenvioDestinationType? destinationType, String? destinationWarehouseId, String? destinationUserId, TenvioUnregisteredUserInput? destinationUnregistered, List<String> notes, bool requiresPhotos, bool highPriority, List<String> packersIds, List<TenvioItemQuantityInput> itemQuantities
});


@override $TenvioUnregisteredUserInputCopyWith<$Res>? get destinationUnregistered;

}
/// @nodoc
class __$TenvioOrderInputCopyWithImpl<$Res>
    implements _$TenvioOrderInputCopyWith<$Res> {
  __$TenvioOrderInputCopyWithImpl(this._self, this._then);

  final _TenvioOrderInput _self;
  final $Res Function(_TenvioOrderInput) _then;

/// Create a copy of TenvioOrderInput
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? id = freezed,Object? warehouseId = freezed,Object? status = null,Object? destinationType = freezed,Object? destinationWarehouseId = freezed,Object? destinationUserId = freezed,Object? destinationUnregistered = freezed,Object? notes = null,Object? requiresPhotos = null,Object? highPriority = null,Object? packersIds = null,Object? itemQuantities = null,}) {
  return _then(_TenvioOrderInput(
id: freezed == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String?,warehouseId: freezed == warehouseId ? _self.warehouseId : warehouseId // ignore: cast_nullable_to_non_nullable
as String?,status: null == status ? _self.status : status // ignore: cast_nullable_to_non_nullable
as TenvioOrderStatus,destinationType: freezed == destinationType ? _self.destinationType : destinationType // ignore: cast_nullable_to_non_nullable
as TenvioDestinationType?,destinationWarehouseId: freezed == destinationWarehouseId ? _self.destinationWarehouseId : destinationWarehouseId // ignore: cast_nullable_to_non_nullable
as String?,destinationUserId: freezed == destinationUserId ? _self.destinationUserId : destinationUserId // ignore: cast_nullable_to_non_nullable
as String?,destinationUnregistered: freezed == destinationUnregistered ? _self.destinationUnregistered : destinationUnregistered // ignore: cast_nullable_to_non_nullable
as TenvioUnregisteredUserInput?,notes: null == notes ? _self.notes : notes // ignore: cast_nullable_to_non_nullable
as List<String>,requiresPhotos: null == requiresPhotos ? _self.requiresPhotos : requiresPhotos // ignore: cast_nullable_to_non_nullable
as bool,highPriority: null == highPriority ? _self.highPriority : highPriority // ignore: cast_nullable_to_non_nullable
as bool,packersIds: null == packersIds ? _self.packersIds : packersIds // ignore: cast_nullable_to_non_nullable
as List<String>,itemQuantities: null == itemQuantities ? _self.itemQuantities : itemQuantities // ignore: cast_nullable_to_non_nullable
as List<TenvioItemQuantityInput>,
  ));
}

/// Create a copy of TenvioOrderInput
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioUnregisteredUserInputCopyWith<$Res>? get destinationUnregistered {
    if (_self.destinationUnregistered == null) {
    return null;
  }

  return $TenvioUnregisteredUserInputCopyWith<$Res>(_self.destinationUnregistered!, (value) {
    return _then(_self.copyWith(destinationUnregistered: value));
  });
}
}


/// @nodoc
mixin _$TenvioOrderPhotos {

/// [status] is the stage of the order when the photos were taken. The backend sends it as a plain string, see
/// [TenvioOrderPhotoStatus] for the known values.
 String? get status;/// [urls] are the URLs of the photos.
 List<String> get urls;/// [packageId] is the identifier of the package related to the photos.
 String? get packageId;/// [package] is the package related to the photos.
 TenvioPackage? get package;
/// Create a copy of TenvioOrderPhotos
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioOrderPhotosCopyWith<TenvioOrderPhotos> get copyWith => _$TenvioOrderPhotosCopyWithImpl<TenvioOrderPhotos>(this as TenvioOrderPhotos, _$identity);

  /// Serializes this TenvioOrderPhotos to a JSON map.
  Map<String, dynamic> toJson();


@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is TenvioOrderPhotos&&(identical(other.status, status) || other.status == status)&&const DeepCollectionEquality().equals(other.urls, urls)&&(identical(other.packageId, packageId) || other.packageId == packageId)&&(identical(other.package, package) || other.package == package));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,status,const DeepCollectionEquality().hash(urls),packageId,package);

@override
String toString() {
  return 'TenvioOrderPhotos(status: $status, urls: $urls, packageId: $packageId, package: $package)';
}


}

/// @nodoc
abstract mixin class $TenvioOrderPhotosCopyWith<$Res>  {
  factory $TenvioOrderPhotosCopyWith(TenvioOrderPhotos value, $Res Function(TenvioOrderPhotos) _then) = _$TenvioOrderPhotosCopyWithImpl;
@useResult
$Res call({
 String? status, List<String> urls, String? packageId, TenvioPackage? package
});


$TenvioPackageCopyWith<$Res>? get package;

}
/// @nodoc
class _$TenvioOrderPhotosCopyWithImpl<$Res>
    implements $TenvioOrderPhotosCopyWith<$Res> {
  _$TenvioOrderPhotosCopyWithImpl(this._self, this._then);

  final TenvioOrderPhotos _self;
  final $Res Function(TenvioOrderPhotos) _then;

/// Create a copy of TenvioOrderPhotos
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? status = freezed,Object? urls = null,Object? packageId = freezed,Object? package = freezed,}) {
  return _then(_self.copyWith(
status: freezed == status ? _self.status : status // ignore: cast_nullable_to_non_nullable
as String?,urls: null == urls ? _self.urls : urls // ignore: cast_nullable_to_non_nullable
as List<String>,packageId: freezed == packageId ? _self.packageId : packageId // ignore: cast_nullable_to_non_nullable
as String?,package: freezed == package ? _self.package : package // ignore: cast_nullable_to_non_nullable
as TenvioPackage?,
  ));
}
/// Create a copy of TenvioOrderPhotos
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioPackageCopyWith<$Res>? get package {
    if (_self.package == null) {
    return null;
  }

  return $TenvioPackageCopyWith<$Res>(_self.package!, (value) {
    return _then(_self.copyWith(package: value));
  });
}
}


/// Adds pattern-matching-related methods to [TenvioOrderPhotos].
extension TenvioOrderPhotosPatterns on TenvioOrderPhotos {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioOrderPhotos value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioOrderPhotos() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioOrderPhotos value)  $default,){
final _that = this;
switch (_that) {
case _TenvioOrderPhotos():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioOrderPhotos value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioOrderPhotos() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String? status,  List<String> urls,  String? packageId,  TenvioPackage? package)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioOrderPhotos() when $default != null:
return $default(_that.status,_that.urls,_that.packageId,_that.package);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String? status,  List<String> urls,  String? packageId,  TenvioPackage? package)  $default,) {final _that = this;
switch (_that) {
case _TenvioOrderPhotos():
return $default(_that.status,_that.urls,_that.packageId,_that.package);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String? status,  List<String> urls,  String? packageId,  TenvioPackage? package)?  $default,) {final _that = this;
switch (_that) {
case _TenvioOrderPhotos() when $default != null:
return $default(_that.status,_that.urls,_that.packageId,_that.package);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioOrderPhotos extends TenvioOrderPhotos {
  const _TenvioOrderPhotos({this.status, this.urls = const [], this.packageId, this.package}): super._();
  factory _TenvioOrderPhotos.fromJson(Map<String, dynamic> json) => _$TenvioOrderPhotosFromJson(json);

/// [status] is the stage of the order when the photos were taken. The backend sends it as a plain string, see
/// [TenvioOrderPhotoStatus] for the known values.
@override final  String? status;
/// [urls] are the URLs of the photos.
@override@JsonKey() final  List<String> urls;
/// [packageId] is the identifier of the package related to the photos.
@override final  String? packageId;
/// [package] is the package related to the photos.
@override final  TenvioPackage? package;

/// Create a copy of TenvioOrderPhotos
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioOrderPhotosCopyWith<_TenvioOrderPhotos> get copyWith => __$TenvioOrderPhotosCopyWithImpl<_TenvioOrderPhotos>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioOrderPhotosToJson(this, );
}

@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is _TenvioOrderPhotos&&(identical(other.status, status) || other.status == status)&&const DeepCollectionEquality().equals(other.urls, urls)&&(identical(other.packageId, packageId) || other.packageId == packageId)&&(identical(other.package, package) || other.package == package));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,status,const DeepCollectionEquality().hash(urls),packageId,package);

@override
String toString() {
  return 'TenvioOrderPhotos(status: $status, urls: $urls, packageId: $packageId, package: $package)';
}


}

/// @nodoc
abstract mixin class _$TenvioOrderPhotosCopyWith<$Res> implements $TenvioOrderPhotosCopyWith<$Res> {
  factory _$TenvioOrderPhotosCopyWith(_TenvioOrderPhotos value, $Res Function(_TenvioOrderPhotos) _then) = __$TenvioOrderPhotosCopyWithImpl;
@override @useResult
$Res call({
 String? status, List<String> urls, String? packageId, TenvioPackage? package
});


@override $TenvioPackageCopyWith<$Res>? get package;

}
/// @nodoc
class __$TenvioOrderPhotosCopyWithImpl<$Res>
    implements _$TenvioOrderPhotosCopyWith<$Res> {
  __$TenvioOrderPhotosCopyWithImpl(this._self, this._then);

  final _TenvioOrderPhotos _self;
  final $Res Function(_TenvioOrderPhotos) _then;

/// Create a copy of TenvioOrderPhotos
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? status = freezed,Object? urls = null,Object? packageId = freezed,Object? package = freezed,}) {
  return _then(_TenvioOrderPhotos(
status: freezed == status ? _self.status : status // ignore: cast_nullable_to_non_nullable
as String?,urls: null == urls ? _self.urls : urls // ignore: cast_nullable_to_non_nullable
as List<String>,packageId: freezed == packageId ? _self.packageId : packageId // ignore: cast_nullable_to_non_nullable
as String?,package: freezed == package ? _self.package : package // ignore: cast_nullable_to_non_nullable
as TenvioPackage?,
  ));
}

/// Create a copy of TenvioOrderPhotos
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioPackageCopyWith<$Res>? get package {
    if (_self.package == null) {
    return null;
  }

  return $TenvioPackageCopyWith<$Res>(_self.package!, (value) {
    return _then(_self.copyWith(package: value));
  });
}
}


/// @nodoc
mixin _$TenvioPackage {

/// [id] is the unique identifier of the package.
 String get id;/// [trackingId] is the tracking number of the package.
 String get trackingId;/// [orderId] is the identifier of the order of the package.
 String? get orderId;/// [order] is the order of the package.
 TenvioOrder? get order;/// [warehouseId] is the identifier of the warehouse where the package is located.
 String? get warehouseId;/// [warehouse] is the warehouse where the package is located.
@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? get warehouse;/// [qrCode] is the QR code of the package, it contains the URI `tenvio://orders/:orderId/packages/:packageId`.
 String? get qrCode;/// [items] are the quantities of matrix items included in the package.
 List<TenvioPackageQuantity>? get items;/// [totalItems] is the total number of physical items included in the package.
 int? get totalItems;/// [destinationType] is the type of the destination.
@JsonKey(fromJson: _tenvioDestinationTypeFromJson) TenvioDestinationType? get destinationType;/// [destinationWarehouse] is the warehouse destination of the package.
@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? get destinationWarehouse;/// [destinationWarehouseId] is the identifier of the warehouse destination of the package.
 String? get destinationWarehouseId;/// [destinationUser] is the user destination of the package.
 User? get destinationUser;/// [destinationUserId] is the identifier of the user destination of the package.
 String? get destinationUserId;/// [destinationUnregistered] is the unregistered user destination of the package.
 TenvioUnregisteredUser? get destinationUnregistered;/// [status] is the status of the package.
@JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) TenvioPackageStatus get status;/// [dropOffFailedReason] is the reason why the drop off of the package failed.
 String? get dropOffFailedReason;/// [packers] are the users in charge of packaging.
 List<User>? get packers;/// [packersIds] are the identifiers of the users in charge of packaging.
 List<String>? get packersIds;/// [driver] is the user in charge of delivering the package.
 User? get driver;/// [driverId] is the identifier of the user in charge of delivering the package.
 String? get driverId;/// [appId] is the identifier of the app that created the package.
 String? get appId;/// [createdAt] is the date when the package was created.
@TimestampConverter() DateTime get createdAt;/// [updatedAt] is the date when the package was last updated.
@TimestampConverter() DateTime get updatedAt;/// [isCurrent] indicates that the driver set this package as the next to be delivered.
 bool get isCurrent;/// [history] is the history of the package.
 List<TenvioPackageHistory>? get history;/// [requiresPhotos] indicates if the package requires photos to be taken.
 bool get requiresPhotos;/// [signature] is the signature of the receiver.
 String? get signature;
/// Create a copy of TenvioPackage
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioPackageCopyWith<TenvioPackage> get copyWith => _$TenvioPackageCopyWithImpl<TenvioPackage>(this as TenvioPackage, _$identity);

  /// Serializes this TenvioPackage to a JSON map.
  Map<String, dynamic> toJson();


@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is TenvioPackage&&(identical(other.id, id) || other.id == id)&&(identical(other.trackingId, trackingId) || other.trackingId == trackingId)&&(identical(other.orderId, orderId) || other.orderId == orderId)&&(identical(other.order, order) || other.order == order)&&(identical(other.warehouseId, warehouseId) || other.warehouseId == warehouseId)&&(identical(other.warehouse, warehouse) || other.warehouse == warehouse)&&(identical(other.qrCode, qrCode) || other.qrCode == qrCode)&&const DeepCollectionEquality().equals(other.items, items)&&(identical(other.totalItems, totalItems) || other.totalItems == totalItems)&&(identical(other.destinationType, destinationType) || other.destinationType == destinationType)&&(identical(other.destinationWarehouse, destinationWarehouse) || other.destinationWarehouse == destinationWarehouse)&&(identical(other.destinationWarehouseId, destinationWarehouseId) || other.destinationWarehouseId == destinationWarehouseId)&&(identical(other.destinationUser, destinationUser) || other.destinationUser == destinationUser)&&(identical(other.destinationUserId, destinationUserId) || other.destinationUserId == destinationUserId)&&(identical(other.destinationUnregistered, destinationUnregistered) || other.destinationUnregistered == destinationUnregistered)&&(identical(other.status, status) || other.status == status)&&(identical(other.dropOffFailedReason, dropOffFailedReason) || other.dropOffFailedReason == dropOffFailedReason)&&const DeepCollectionEquality().equals(other.packers, packers)&&const DeepCollectionEquality().equals(other.packersIds, packersIds)&&(identical(other.driver, driver) || other.driver == driver)&&(identical(other.driverId, driverId) || other.driverId == driverId)&&(identical(other.appId, appId) || other.appId == appId)&&(identical(other.createdAt, createdAt) || other.createdAt == createdAt)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt)&&(identical(other.isCurrent, isCurrent) || other.isCurrent == isCurrent)&&const DeepCollectionEquality().equals(other.history, history)&&(identical(other.requiresPhotos, requiresPhotos) || other.requiresPhotos == requiresPhotos)&&(identical(other.signature, signature) || other.signature == signature));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hashAll([runtimeType,id,trackingId,orderId,order,warehouseId,warehouse,qrCode,const DeepCollectionEquality().hash(items),totalItems,destinationType,destinationWarehouse,destinationWarehouseId,destinationUser,destinationUserId,destinationUnregistered,status,dropOffFailedReason,const DeepCollectionEquality().hash(packers),const DeepCollectionEquality().hash(packersIds),driver,driverId,appId,createdAt,updatedAt,isCurrent,const DeepCollectionEquality().hash(history),requiresPhotos,signature]);

@override
String toString() {
  return 'TenvioPackage(id: $id, trackingId: $trackingId, orderId: $orderId, order: $order, warehouseId: $warehouseId, warehouse: $warehouse, qrCode: $qrCode, items: $items, totalItems: $totalItems, destinationType: $destinationType, destinationWarehouse: $destinationWarehouse, destinationWarehouseId: $destinationWarehouseId, destinationUser: $destinationUser, destinationUserId: $destinationUserId, destinationUnregistered: $destinationUnregistered, status: $status, dropOffFailedReason: $dropOffFailedReason, packers: $packers, packersIds: $packersIds, driver: $driver, driverId: $driverId, appId: $appId, createdAt: $createdAt, updatedAt: $updatedAt, isCurrent: $isCurrent, history: $history, requiresPhotos: $requiresPhotos, signature: $signature)';
}


}

/// @nodoc
abstract mixin class $TenvioPackageCopyWith<$Res>  {
  factory $TenvioPackageCopyWith(TenvioPackage value, $Res Function(TenvioPackage) _then) = _$TenvioPackageCopyWithImpl;
@useResult
$Res call({
 String id, String trackingId, String? orderId, TenvioOrder? order, String? warehouseId,@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? warehouse, String? qrCode, List<TenvioPackageQuantity>? items, int? totalItems,@JsonKey(fromJson: _tenvioDestinationTypeFromJson) TenvioDestinationType? destinationType,@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? destinationWarehouse, String? destinationWarehouseId, User? destinationUser, String? destinationUserId, TenvioUnregisteredUser? destinationUnregistered,@JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) TenvioPackageStatus status, String? dropOffFailedReason, List<User>? packers, List<String>? packersIds, User? driver, String? driverId, String? appId,@TimestampConverter() DateTime createdAt,@TimestampConverter() DateTime updatedAt, bool isCurrent, List<TenvioPackageHistory>? history, bool requiresPhotos, String? signature
});


$TenvioOrderCopyWith<$Res>? get order;$AssetCopyWith<$Res>? get warehouse;$AssetCopyWith<$Res>? get destinationWarehouse;$UserCopyWith<$Res>? get destinationUser;$TenvioUnregisteredUserCopyWith<$Res>? get destinationUnregistered;$UserCopyWith<$Res>? get driver;

}
/// @nodoc
class _$TenvioPackageCopyWithImpl<$Res>
    implements $TenvioPackageCopyWith<$Res> {
  _$TenvioPackageCopyWithImpl(this._self, this._then);

  final TenvioPackage _self;
  final $Res Function(TenvioPackage) _then;

/// Create a copy of TenvioPackage
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? id = null,Object? trackingId = null,Object? orderId = freezed,Object? order = freezed,Object? warehouseId = freezed,Object? warehouse = freezed,Object? qrCode = freezed,Object? items = freezed,Object? totalItems = freezed,Object? destinationType = freezed,Object? destinationWarehouse = freezed,Object? destinationWarehouseId = freezed,Object? destinationUser = freezed,Object? destinationUserId = freezed,Object? destinationUnregistered = freezed,Object? status = null,Object? dropOffFailedReason = freezed,Object? packers = freezed,Object? packersIds = freezed,Object? driver = freezed,Object? driverId = freezed,Object? appId = freezed,Object? createdAt = null,Object? updatedAt = null,Object? isCurrent = null,Object? history = freezed,Object? requiresPhotos = null,Object? signature = freezed,}) {
  return _then(_self.copyWith(
id: null == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String,trackingId: null == trackingId ? _self.trackingId : trackingId // ignore: cast_nullable_to_non_nullable
as String,orderId: freezed == orderId ? _self.orderId : orderId // ignore: cast_nullable_to_non_nullable
as String?,order: freezed == order ? _self.order : order // ignore: cast_nullable_to_non_nullable
as TenvioOrder?,warehouseId: freezed == warehouseId ? _self.warehouseId : warehouseId // ignore: cast_nullable_to_non_nullable
as String?,warehouse: freezed == warehouse ? _self.warehouse : warehouse // ignore: cast_nullable_to_non_nullable
as Asset?,qrCode: freezed == qrCode ? _self.qrCode : qrCode // ignore: cast_nullable_to_non_nullable
as String?,items: freezed == items ? _self.items : items // ignore: cast_nullable_to_non_nullable
as List<TenvioPackageQuantity>?,totalItems: freezed == totalItems ? _self.totalItems : totalItems // ignore: cast_nullable_to_non_nullable
as int?,destinationType: freezed == destinationType ? _self.destinationType : destinationType // ignore: cast_nullable_to_non_nullable
as TenvioDestinationType?,destinationWarehouse: freezed == destinationWarehouse ? _self.destinationWarehouse : destinationWarehouse // ignore: cast_nullable_to_non_nullable
as Asset?,destinationWarehouseId: freezed == destinationWarehouseId ? _self.destinationWarehouseId : destinationWarehouseId // ignore: cast_nullable_to_non_nullable
as String?,destinationUser: freezed == destinationUser ? _self.destinationUser : destinationUser // ignore: cast_nullable_to_non_nullable
as User?,destinationUserId: freezed == destinationUserId ? _self.destinationUserId : destinationUserId // ignore: cast_nullable_to_non_nullable
as String?,destinationUnregistered: freezed == destinationUnregistered ? _self.destinationUnregistered : destinationUnregistered // ignore: cast_nullable_to_non_nullable
as TenvioUnregisteredUser?,status: null == status ? _self.status : status // ignore: cast_nullable_to_non_nullable
as TenvioPackageStatus,dropOffFailedReason: freezed == dropOffFailedReason ? _self.dropOffFailedReason : dropOffFailedReason // ignore: cast_nullable_to_non_nullable
as String?,packers: freezed == packers ? _self.packers : packers // ignore: cast_nullable_to_non_nullable
as List<User>?,packersIds: freezed == packersIds ? _self.packersIds : packersIds // ignore: cast_nullable_to_non_nullable
as List<String>?,driver: freezed == driver ? _self.driver : driver // ignore: cast_nullable_to_non_nullable
as User?,driverId: freezed == driverId ? _self.driverId : driverId // ignore: cast_nullable_to_non_nullable
as String?,appId: freezed == appId ? _self.appId : appId // ignore: cast_nullable_to_non_nullable
as String?,createdAt: null == createdAt ? _self.createdAt : createdAt // ignore: cast_nullable_to_non_nullable
as DateTime,updatedAt: null == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime,isCurrent: null == isCurrent ? _self.isCurrent : isCurrent // ignore: cast_nullable_to_non_nullable
as bool,history: freezed == history ? _self.history : history // ignore: cast_nullable_to_non_nullable
as List<TenvioPackageHistory>?,requiresPhotos: null == requiresPhotos ? _self.requiresPhotos : requiresPhotos // ignore: cast_nullable_to_non_nullable
as bool,signature: freezed == signature ? _self.signature : signature // ignore: cast_nullable_to_non_nullable
as String?,
  ));
}
/// Create a copy of TenvioPackage
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioOrderCopyWith<$Res>? get order {
    if (_self.order == null) {
    return null;
  }

  return $TenvioOrderCopyWith<$Res>(_self.order!, (value) {
    return _then(_self.copyWith(order: value));
  });
}/// Create a copy of TenvioPackage
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$AssetCopyWith<$Res>? get warehouse {
    if (_self.warehouse == null) {
    return null;
  }

  return $AssetCopyWith<$Res>(_self.warehouse!, (value) {
    return _then(_self.copyWith(warehouse: value));
  });
}/// Create a copy of TenvioPackage
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$AssetCopyWith<$Res>? get destinationWarehouse {
    if (_self.destinationWarehouse == null) {
    return null;
  }

  return $AssetCopyWith<$Res>(_self.destinationWarehouse!, (value) {
    return _then(_self.copyWith(destinationWarehouse: value));
  });
}/// Create a copy of TenvioPackage
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$UserCopyWith<$Res>? get destinationUser {
    if (_self.destinationUser == null) {
    return null;
  }

  return $UserCopyWith<$Res>(_self.destinationUser!, (value) {
    return _then(_self.copyWith(destinationUser: value));
  });
}/// Create a copy of TenvioPackage
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioUnregisteredUserCopyWith<$Res>? get destinationUnregistered {
    if (_self.destinationUnregistered == null) {
    return null;
  }

  return $TenvioUnregisteredUserCopyWith<$Res>(_self.destinationUnregistered!, (value) {
    return _then(_self.copyWith(destinationUnregistered: value));
  });
}/// Create a copy of TenvioPackage
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$UserCopyWith<$Res>? get driver {
    if (_self.driver == null) {
    return null;
  }

  return $UserCopyWith<$Res>(_self.driver!, (value) {
    return _then(_self.copyWith(driver: value));
  });
}
}


/// Adds pattern-matching-related methods to [TenvioPackage].
extension TenvioPackagePatterns on TenvioPackage {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioPackage value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioPackage() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioPackage value)  $default,){
final _that = this;
switch (_that) {
case _TenvioPackage():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioPackage value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioPackage() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String id,  String trackingId,  String? orderId,  TenvioOrder? order,  String? warehouseId, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? warehouse,  String? qrCode,  List<TenvioPackageQuantity>? items,  int? totalItems, @JsonKey(fromJson: _tenvioDestinationTypeFromJson)  TenvioDestinationType? destinationType, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? destinationWarehouse,  String? destinationWarehouseId,  User? destinationUser,  String? destinationUserId,  TenvioUnregisteredUser? destinationUnregistered, @JsonKey(unknownEnumValue: TenvioPackageStatus.unknown)  TenvioPackageStatus status,  String? dropOffFailedReason,  List<User>? packers,  List<String>? packersIds,  User? driver,  String? driverId,  String? appId, @TimestampConverter()  DateTime createdAt, @TimestampConverter()  DateTime updatedAt,  bool isCurrent,  List<TenvioPackageHistory>? history,  bool requiresPhotos,  String? signature)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioPackage() when $default != null:
return $default(_that.id,_that.trackingId,_that.orderId,_that.order,_that.warehouseId,_that.warehouse,_that.qrCode,_that.items,_that.totalItems,_that.destinationType,_that.destinationWarehouse,_that.destinationWarehouseId,_that.destinationUser,_that.destinationUserId,_that.destinationUnregistered,_that.status,_that.dropOffFailedReason,_that.packers,_that.packersIds,_that.driver,_that.driverId,_that.appId,_that.createdAt,_that.updatedAt,_that.isCurrent,_that.history,_that.requiresPhotos,_that.signature);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String id,  String trackingId,  String? orderId,  TenvioOrder? order,  String? warehouseId, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? warehouse,  String? qrCode,  List<TenvioPackageQuantity>? items,  int? totalItems, @JsonKey(fromJson: _tenvioDestinationTypeFromJson)  TenvioDestinationType? destinationType, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? destinationWarehouse,  String? destinationWarehouseId,  User? destinationUser,  String? destinationUserId,  TenvioUnregisteredUser? destinationUnregistered, @JsonKey(unknownEnumValue: TenvioPackageStatus.unknown)  TenvioPackageStatus status,  String? dropOffFailedReason,  List<User>? packers,  List<String>? packersIds,  User? driver,  String? driverId,  String? appId, @TimestampConverter()  DateTime createdAt, @TimestampConverter()  DateTime updatedAt,  bool isCurrent,  List<TenvioPackageHistory>? history,  bool requiresPhotos,  String? signature)  $default,) {final _that = this;
switch (_that) {
case _TenvioPackage():
return $default(_that.id,_that.trackingId,_that.orderId,_that.order,_that.warehouseId,_that.warehouse,_that.qrCode,_that.items,_that.totalItems,_that.destinationType,_that.destinationWarehouse,_that.destinationWarehouseId,_that.destinationUser,_that.destinationUserId,_that.destinationUnregistered,_that.status,_that.dropOffFailedReason,_that.packers,_that.packersIds,_that.driver,_that.driverId,_that.appId,_that.createdAt,_that.updatedAt,_that.isCurrent,_that.history,_that.requiresPhotos,_that.signature);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String id,  String trackingId,  String? orderId,  TenvioOrder? order,  String? warehouseId, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? warehouse,  String? qrCode,  List<TenvioPackageQuantity>? items,  int? totalItems, @JsonKey(fromJson: _tenvioDestinationTypeFromJson)  TenvioDestinationType? destinationType, @JsonKey(fromJson: _tenvioWarehouseFromJson)  Asset? destinationWarehouse,  String? destinationWarehouseId,  User? destinationUser,  String? destinationUserId,  TenvioUnregisteredUser? destinationUnregistered, @JsonKey(unknownEnumValue: TenvioPackageStatus.unknown)  TenvioPackageStatus status,  String? dropOffFailedReason,  List<User>? packers,  List<String>? packersIds,  User? driver,  String? driverId,  String? appId, @TimestampConverter()  DateTime createdAt, @TimestampConverter()  DateTime updatedAt,  bool isCurrent,  List<TenvioPackageHistory>? history,  bool requiresPhotos,  String? signature)?  $default,) {final _that = this;
switch (_that) {
case _TenvioPackage() when $default != null:
return $default(_that.id,_that.trackingId,_that.orderId,_that.order,_that.warehouseId,_that.warehouse,_that.qrCode,_that.items,_that.totalItems,_that.destinationType,_that.destinationWarehouse,_that.destinationWarehouseId,_that.destinationUser,_that.destinationUserId,_that.destinationUnregistered,_that.status,_that.dropOffFailedReason,_that.packers,_that.packersIds,_that.driver,_that.driverId,_that.appId,_that.createdAt,_that.updatedAt,_that.isCurrent,_that.history,_that.requiresPhotos,_that.signature);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioPackage extends TenvioPackage {
  const _TenvioPackage({required this.id, required this.trackingId, this.orderId, this.order, this.warehouseId, @JsonKey(fromJson: _tenvioWarehouseFromJson) this.warehouse, this.qrCode, this.items, this.totalItems, @JsonKey(fromJson: _tenvioDestinationTypeFromJson) this.destinationType, @JsonKey(fromJson: _tenvioWarehouseFromJson) this.destinationWarehouse, this.destinationWarehouseId, this.destinationUser, this.destinationUserId, this.destinationUnregistered, @JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) required this.status, this.dropOffFailedReason, this.packers, this.packersIds, this.driver, this.driverId, this.appId, @TimestampConverter() required this.createdAt, @TimestampConverter() required this.updatedAt, this.isCurrent = false, this.history, this.requiresPhotos = false, this.signature}): super._();
  factory _TenvioPackage.fromJson(Map<String, dynamic> json) => _$TenvioPackageFromJson(json);

/// [id] is the unique identifier of the package.
@override final  String id;
/// [trackingId] is the tracking number of the package.
@override final  String trackingId;
/// [orderId] is the identifier of the order of the package.
@override final  String? orderId;
/// [order] is the order of the package.
@override final  TenvioOrder? order;
/// [warehouseId] is the identifier of the warehouse where the package is located.
@override final  String? warehouseId;
/// [warehouse] is the warehouse where the package is located.
@override@JsonKey(fromJson: _tenvioWarehouseFromJson) final  Asset? warehouse;
/// [qrCode] is the QR code of the package, it contains the URI `tenvio://orders/:orderId/packages/:packageId`.
@override final  String? qrCode;
/// [items] are the quantities of matrix items included in the package.
@override final  List<TenvioPackageQuantity>? items;
/// [totalItems] is the total number of physical items included in the package.
@override final  int? totalItems;
/// [destinationType] is the type of the destination.
@override@JsonKey(fromJson: _tenvioDestinationTypeFromJson) final  TenvioDestinationType? destinationType;
/// [destinationWarehouse] is the warehouse destination of the package.
@override@JsonKey(fromJson: _tenvioWarehouseFromJson) final  Asset? destinationWarehouse;
/// [destinationWarehouseId] is the identifier of the warehouse destination of the package.
@override final  String? destinationWarehouseId;
/// [destinationUser] is the user destination of the package.
@override final  User? destinationUser;
/// [destinationUserId] is the identifier of the user destination of the package.
@override final  String? destinationUserId;
/// [destinationUnregistered] is the unregistered user destination of the package.
@override final  TenvioUnregisteredUser? destinationUnregistered;
/// [status] is the status of the package.
@override@JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) final  TenvioPackageStatus status;
/// [dropOffFailedReason] is the reason why the drop off of the package failed.
@override final  String? dropOffFailedReason;
/// [packers] are the users in charge of packaging.
@override final  List<User>? packers;
/// [packersIds] are the identifiers of the users in charge of packaging.
@override final  List<String>? packersIds;
/// [driver] is the user in charge of delivering the package.
@override final  User? driver;
/// [driverId] is the identifier of the user in charge of delivering the package.
@override final  String? driverId;
/// [appId] is the identifier of the app that created the package.
@override final  String? appId;
/// [createdAt] is the date when the package was created.
@override@TimestampConverter() final  DateTime createdAt;
/// [updatedAt] is the date when the package was last updated.
@override@TimestampConverter() final  DateTime updatedAt;
/// [isCurrent] indicates that the driver set this package as the next to be delivered.
@override@JsonKey() final  bool isCurrent;
/// [history] is the history of the package.
@override final  List<TenvioPackageHistory>? history;
/// [requiresPhotos] indicates if the package requires photos to be taken.
@override@JsonKey() final  bool requiresPhotos;
/// [signature] is the signature of the receiver.
@override final  String? signature;

/// Create a copy of TenvioPackage
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioPackageCopyWith<_TenvioPackage> get copyWith => __$TenvioPackageCopyWithImpl<_TenvioPackage>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioPackageToJson(this, );
}

@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is _TenvioPackage&&(identical(other.id, id) || other.id == id)&&(identical(other.trackingId, trackingId) || other.trackingId == trackingId)&&(identical(other.orderId, orderId) || other.orderId == orderId)&&(identical(other.order, order) || other.order == order)&&(identical(other.warehouseId, warehouseId) || other.warehouseId == warehouseId)&&(identical(other.warehouse, warehouse) || other.warehouse == warehouse)&&(identical(other.qrCode, qrCode) || other.qrCode == qrCode)&&const DeepCollectionEquality().equals(other.items, items)&&(identical(other.totalItems, totalItems) || other.totalItems == totalItems)&&(identical(other.destinationType, destinationType) || other.destinationType == destinationType)&&(identical(other.destinationWarehouse, destinationWarehouse) || other.destinationWarehouse == destinationWarehouse)&&(identical(other.destinationWarehouseId, destinationWarehouseId) || other.destinationWarehouseId == destinationWarehouseId)&&(identical(other.destinationUser, destinationUser) || other.destinationUser == destinationUser)&&(identical(other.destinationUserId, destinationUserId) || other.destinationUserId == destinationUserId)&&(identical(other.destinationUnregistered, destinationUnregistered) || other.destinationUnregistered == destinationUnregistered)&&(identical(other.status, status) || other.status == status)&&(identical(other.dropOffFailedReason, dropOffFailedReason) || other.dropOffFailedReason == dropOffFailedReason)&&const DeepCollectionEquality().equals(other.packers, packers)&&const DeepCollectionEquality().equals(other.packersIds, packersIds)&&(identical(other.driver, driver) || other.driver == driver)&&(identical(other.driverId, driverId) || other.driverId == driverId)&&(identical(other.appId, appId) || other.appId == appId)&&(identical(other.createdAt, createdAt) || other.createdAt == createdAt)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt)&&(identical(other.isCurrent, isCurrent) || other.isCurrent == isCurrent)&&const DeepCollectionEquality().equals(other.history, history)&&(identical(other.requiresPhotos, requiresPhotos) || other.requiresPhotos == requiresPhotos)&&(identical(other.signature, signature) || other.signature == signature));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hashAll([runtimeType,id,trackingId,orderId,order,warehouseId,warehouse,qrCode,const DeepCollectionEquality().hash(items),totalItems,destinationType,destinationWarehouse,destinationWarehouseId,destinationUser,destinationUserId,destinationUnregistered,status,dropOffFailedReason,const DeepCollectionEquality().hash(packers),const DeepCollectionEquality().hash(packersIds),driver,driverId,appId,createdAt,updatedAt,isCurrent,const DeepCollectionEquality().hash(history),requiresPhotos,signature]);

@override
String toString() {
  return 'TenvioPackage(id: $id, trackingId: $trackingId, orderId: $orderId, order: $order, warehouseId: $warehouseId, warehouse: $warehouse, qrCode: $qrCode, items: $items, totalItems: $totalItems, destinationType: $destinationType, destinationWarehouse: $destinationWarehouse, destinationWarehouseId: $destinationWarehouseId, destinationUser: $destinationUser, destinationUserId: $destinationUserId, destinationUnregistered: $destinationUnregistered, status: $status, dropOffFailedReason: $dropOffFailedReason, packers: $packers, packersIds: $packersIds, driver: $driver, driverId: $driverId, appId: $appId, createdAt: $createdAt, updatedAt: $updatedAt, isCurrent: $isCurrent, history: $history, requiresPhotos: $requiresPhotos, signature: $signature)';
}


}

/// @nodoc
abstract mixin class _$TenvioPackageCopyWith<$Res> implements $TenvioPackageCopyWith<$Res> {
  factory _$TenvioPackageCopyWith(_TenvioPackage value, $Res Function(_TenvioPackage) _then) = __$TenvioPackageCopyWithImpl;
@override @useResult
$Res call({
 String id, String trackingId, String? orderId, TenvioOrder? order, String? warehouseId,@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? warehouse, String? qrCode, List<TenvioPackageQuantity>? items, int? totalItems,@JsonKey(fromJson: _tenvioDestinationTypeFromJson) TenvioDestinationType? destinationType,@JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? destinationWarehouse, String? destinationWarehouseId, User? destinationUser, String? destinationUserId, TenvioUnregisteredUser? destinationUnregistered,@JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) TenvioPackageStatus status, String? dropOffFailedReason, List<User>? packers, List<String>? packersIds, User? driver, String? driverId, String? appId,@TimestampConverter() DateTime createdAt,@TimestampConverter() DateTime updatedAt, bool isCurrent, List<TenvioPackageHistory>? history, bool requiresPhotos, String? signature
});


@override $TenvioOrderCopyWith<$Res>? get order;@override $AssetCopyWith<$Res>? get warehouse;@override $AssetCopyWith<$Res>? get destinationWarehouse;@override $UserCopyWith<$Res>? get destinationUser;@override $TenvioUnregisteredUserCopyWith<$Res>? get destinationUnregistered;@override $UserCopyWith<$Res>? get driver;

}
/// @nodoc
class __$TenvioPackageCopyWithImpl<$Res>
    implements _$TenvioPackageCopyWith<$Res> {
  __$TenvioPackageCopyWithImpl(this._self, this._then);

  final _TenvioPackage _self;
  final $Res Function(_TenvioPackage) _then;

/// Create a copy of TenvioPackage
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? id = null,Object? trackingId = null,Object? orderId = freezed,Object? order = freezed,Object? warehouseId = freezed,Object? warehouse = freezed,Object? qrCode = freezed,Object? items = freezed,Object? totalItems = freezed,Object? destinationType = freezed,Object? destinationWarehouse = freezed,Object? destinationWarehouseId = freezed,Object? destinationUser = freezed,Object? destinationUserId = freezed,Object? destinationUnregistered = freezed,Object? status = null,Object? dropOffFailedReason = freezed,Object? packers = freezed,Object? packersIds = freezed,Object? driver = freezed,Object? driverId = freezed,Object? appId = freezed,Object? createdAt = null,Object? updatedAt = null,Object? isCurrent = null,Object? history = freezed,Object? requiresPhotos = null,Object? signature = freezed,}) {
  return _then(_TenvioPackage(
id: null == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String,trackingId: null == trackingId ? _self.trackingId : trackingId // ignore: cast_nullable_to_non_nullable
as String,orderId: freezed == orderId ? _self.orderId : orderId // ignore: cast_nullable_to_non_nullable
as String?,order: freezed == order ? _self.order : order // ignore: cast_nullable_to_non_nullable
as TenvioOrder?,warehouseId: freezed == warehouseId ? _self.warehouseId : warehouseId // ignore: cast_nullable_to_non_nullable
as String?,warehouse: freezed == warehouse ? _self.warehouse : warehouse // ignore: cast_nullable_to_non_nullable
as Asset?,qrCode: freezed == qrCode ? _self.qrCode : qrCode // ignore: cast_nullable_to_non_nullable
as String?,items: freezed == items ? _self.items : items // ignore: cast_nullable_to_non_nullable
as List<TenvioPackageQuantity>?,totalItems: freezed == totalItems ? _self.totalItems : totalItems // ignore: cast_nullable_to_non_nullable
as int?,destinationType: freezed == destinationType ? _self.destinationType : destinationType // ignore: cast_nullable_to_non_nullable
as TenvioDestinationType?,destinationWarehouse: freezed == destinationWarehouse ? _self.destinationWarehouse : destinationWarehouse // ignore: cast_nullable_to_non_nullable
as Asset?,destinationWarehouseId: freezed == destinationWarehouseId ? _self.destinationWarehouseId : destinationWarehouseId // ignore: cast_nullable_to_non_nullable
as String?,destinationUser: freezed == destinationUser ? _self.destinationUser : destinationUser // ignore: cast_nullable_to_non_nullable
as User?,destinationUserId: freezed == destinationUserId ? _self.destinationUserId : destinationUserId // ignore: cast_nullable_to_non_nullable
as String?,destinationUnregistered: freezed == destinationUnregistered ? _self.destinationUnregistered : destinationUnregistered // ignore: cast_nullable_to_non_nullable
as TenvioUnregisteredUser?,status: null == status ? _self.status : status // ignore: cast_nullable_to_non_nullable
as TenvioPackageStatus,dropOffFailedReason: freezed == dropOffFailedReason ? _self.dropOffFailedReason : dropOffFailedReason // ignore: cast_nullable_to_non_nullable
as String?,packers: freezed == packers ? _self.packers : packers // ignore: cast_nullable_to_non_nullable
as List<User>?,packersIds: freezed == packersIds ? _self.packersIds : packersIds // ignore: cast_nullable_to_non_nullable
as List<String>?,driver: freezed == driver ? _self.driver : driver // ignore: cast_nullable_to_non_nullable
as User?,driverId: freezed == driverId ? _self.driverId : driverId // ignore: cast_nullable_to_non_nullable
as String?,appId: freezed == appId ? _self.appId : appId // ignore: cast_nullable_to_non_nullable
as String?,createdAt: null == createdAt ? _self.createdAt : createdAt // ignore: cast_nullable_to_non_nullable
as DateTime,updatedAt: null == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime,isCurrent: null == isCurrent ? _self.isCurrent : isCurrent // ignore: cast_nullable_to_non_nullable
as bool,history: freezed == history ? _self.history : history // ignore: cast_nullable_to_non_nullable
as List<TenvioPackageHistory>?,requiresPhotos: null == requiresPhotos ? _self.requiresPhotos : requiresPhotos // ignore: cast_nullable_to_non_nullable
as bool,signature: freezed == signature ? _self.signature : signature // ignore: cast_nullable_to_non_nullable
as String?,
  ));
}

/// Create a copy of TenvioPackage
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioOrderCopyWith<$Res>? get order {
    if (_self.order == null) {
    return null;
  }

  return $TenvioOrderCopyWith<$Res>(_self.order!, (value) {
    return _then(_self.copyWith(order: value));
  });
}/// Create a copy of TenvioPackage
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$AssetCopyWith<$Res>? get warehouse {
    if (_self.warehouse == null) {
    return null;
  }

  return $AssetCopyWith<$Res>(_self.warehouse!, (value) {
    return _then(_self.copyWith(warehouse: value));
  });
}/// Create a copy of TenvioPackage
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$AssetCopyWith<$Res>? get destinationWarehouse {
    if (_self.destinationWarehouse == null) {
    return null;
  }

  return $AssetCopyWith<$Res>(_self.destinationWarehouse!, (value) {
    return _then(_self.copyWith(destinationWarehouse: value));
  });
}/// Create a copy of TenvioPackage
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$UserCopyWith<$Res>? get destinationUser {
    if (_self.destinationUser == null) {
    return null;
  }

  return $UserCopyWith<$Res>(_self.destinationUser!, (value) {
    return _then(_self.copyWith(destinationUser: value));
  });
}/// Create a copy of TenvioPackage
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioUnregisteredUserCopyWith<$Res>? get destinationUnregistered {
    if (_self.destinationUnregistered == null) {
    return null;
  }

  return $TenvioUnregisteredUserCopyWith<$Res>(_self.destinationUnregistered!, (value) {
    return _then(_self.copyWith(destinationUnregistered: value));
  });
}/// Create a copy of TenvioPackage
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$UserCopyWith<$Res>? get driver {
    if (_self.driver == null) {
    return null;
  }

  return $UserCopyWith<$Res>(_self.driver!, (value) {
    return _then(_self.copyWith(driver: value));
  });
}
}


/// @nodoc
mixin _$TenvioPackageHistory {

/// [status] is the status of the package after the change.
@JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) TenvioPackageStatus get status;/// [latitude] is the latitude of the change, based on the driver's location.
 double? get latitude;/// [longitude] is the longitude of the change, based on the driver's location.
 double? get longitude;/// [updatedAt] is the date when the change was made.
@TimestampConverter() DateTime get updatedAt;/// [madeBy] is the user that made the change.
 User? get madeBy;/// [madeById] is the identifier of the user that made the change.
 String? get madeById;/// [images] are the images related to the change.
 List<String>? get images;
/// Create a copy of TenvioPackageHistory
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioPackageHistoryCopyWith<TenvioPackageHistory> get copyWith => _$TenvioPackageHistoryCopyWithImpl<TenvioPackageHistory>(this as TenvioPackageHistory, _$identity);

  /// Serializes this TenvioPackageHistory to a JSON map.
  Map<String, dynamic> toJson();


@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is TenvioPackageHistory&&(identical(other.status, status) || other.status == status)&&(identical(other.latitude, latitude) || other.latitude == latitude)&&(identical(other.longitude, longitude) || other.longitude == longitude)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt)&&(identical(other.madeBy, madeBy) || other.madeBy == madeBy)&&(identical(other.madeById, madeById) || other.madeById == madeById)&&const DeepCollectionEquality().equals(other.images, images));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,status,latitude,longitude,updatedAt,madeBy,madeById,const DeepCollectionEquality().hash(images));

@override
String toString() {
  return 'TenvioPackageHistory(status: $status, latitude: $latitude, longitude: $longitude, updatedAt: $updatedAt, madeBy: $madeBy, madeById: $madeById, images: $images)';
}


}

/// @nodoc
abstract mixin class $TenvioPackageHistoryCopyWith<$Res>  {
  factory $TenvioPackageHistoryCopyWith(TenvioPackageHistory value, $Res Function(TenvioPackageHistory) _then) = _$TenvioPackageHistoryCopyWithImpl;
@useResult
$Res call({
@JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) TenvioPackageStatus status, double? latitude, double? longitude,@TimestampConverter() DateTime updatedAt, User? madeBy, String? madeById, List<String>? images
});


$UserCopyWith<$Res>? get madeBy;

}
/// @nodoc
class _$TenvioPackageHistoryCopyWithImpl<$Res>
    implements $TenvioPackageHistoryCopyWith<$Res> {
  _$TenvioPackageHistoryCopyWithImpl(this._self, this._then);

  final TenvioPackageHistory _self;
  final $Res Function(TenvioPackageHistory) _then;

/// Create a copy of TenvioPackageHistory
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? status = null,Object? latitude = freezed,Object? longitude = freezed,Object? updatedAt = null,Object? madeBy = freezed,Object? madeById = freezed,Object? images = freezed,}) {
  return _then(_self.copyWith(
status: null == status ? _self.status : status // ignore: cast_nullable_to_non_nullable
as TenvioPackageStatus,latitude: freezed == latitude ? _self.latitude : latitude // ignore: cast_nullable_to_non_nullable
as double?,longitude: freezed == longitude ? _self.longitude : longitude // ignore: cast_nullable_to_non_nullable
as double?,updatedAt: null == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime,madeBy: freezed == madeBy ? _self.madeBy : madeBy // ignore: cast_nullable_to_non_nullable
as User?,madeById: freezed == madeById ? _self.madeById : madeById // ignore: cast_nullable_to_non_nullable
as String?,images: freezed == images ? _self.images : images // ignore: cast_nullable_to_non_nullable
as List<String>?,
  ));
}
/// Create a copy of TenvioPackageHistory
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$UserCopyWith<$Res>? get madeBy {
    if (_self.madeBy == null) {
    return null;
  }

  return $UserCopyWith<$Res>(_self.madeBy!, (value) {
    return _then(_self.copyWith(madeBy: value));
  });
}
}


/// Adds pattern-matching-related methods to [TenvioPackageHistory].
extension TenvioPackageHistoryPatterns on TenvioPackageHistory {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioPackageHistory value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioPackageHistory() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioPackageHistory value)  $default,){
final _that = this;
switch (_that) {
case _TenvioPackageHistory():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioPackageHistory value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioPackageHistory() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function(@JsonKey(unknownEnumValue: TenvioPackageStatus.unknown)  TenvioPackageStatus status,  double? latitude,  double? longitude, @TimestampConverter()  DateTime updatedAt,  User? madeBy,  String? madeById,  List<String>? images)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioPackageHistory() when $default != null:
return $default(_that.status,_that.latitude,_that.longitude,_that.updatedAt,_that.madeBy,_that.madeById,_that.images);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function(@JsonKey(unknownEnumValue: TenvioPackageStatus.unknown)  TenvioPackageStatus status,  double? latitude,  double? longitude, @TimestampConverter()  DateTime updatedAt,  User? madeBy,  String? madeById,  List<String>? images)  $default,) {final _that = this;
switch (_that) {
case _TenvioPackageHistory():
return $default(_that.status,_that.latitude,_that.longitude,_that.updatedAt,_that.madeBy,_that.madeById,_that.images);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function(@JsonKey(unknownEnumValue: TenvioPackageStatus.unknown)  TenvioPackageStatus status,  double? latitude,  double? longitude, @TimestampConverter()  DateTime updatedAt,  User? madeBy,  String? madeById,  List<String>? images)?  $default,) {final _that = this;
switch (_that) {
case _TenvioPackageHistory() when $default != null:
return $default(_that.status,_that.latitude,_that.longitude,_that.updatedAt,_that.madeBy,_that.madeById,_that.images);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioPackageHistory extends TenvioPackageHistory {
  const _TenvioPackageHistory({@JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) required this.status, this.latitude, this.longitude, @TimestampConverter() required this.updatedAt, this.madeBy, this.madeById, this.images}): super._();
  factory _TenvioPackageHistory.fromJson(Map<String, dynamic> json) => _$TenvioPackageHistoryFromJson(json);

/// [status] is the status of the package after the change.
@override@JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) final  TenvioPackageStatus status;
/// [latitude] is the latitude of the change, based on the driver's location.
@override final  double? latitude;
/// [longitude] is the longitude of the change, based on the driver's location.
@override final  double? longitude;
/// [updatedAt] is the date when the change was made.
@override@TimestampConverter() final  DateTime updatedAt;
/// [madeBy] is the user that made the change.
@override final  User? madeBy;
/// [madeById] is the identifier of the user that made the change.
@override final  String? madeById;
/// [images] are the images related to the change.
@override final  List<String>? images;

/// Create a copy of TenvioPackageHistory
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioPackageHistoryCopyWith<_TenvioPackageHistory> get copyWith => __$TenvioPackageHistoryCopyWithImpl<_TenvioPackageHistory>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioPackageHistoryToJson(this, );
}

@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is _TenvioPackageHistory&&(identical(other.status, status) || other.status == status)&&(identical(other.latitude, latitude) || other.latitude == latitude)&&(identical(other.longitude, longitude) || other.longitude == longitude)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt)&&(identical(other.madeBy, madeBy) || other.madeBy == madeBy)&&(identical(other.madeById, madeById) || other.madeById == madeById)&&const DeepCollectionEquality().equals(other.images, images));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,status,latitude,longitude,updatedAt,madeBy,madeById,const DeepCollectionEquality().hash(images));

@override
String toString() {
  return 'TenvioPackageHistory(status: $status, latitude: $latitude, longitude: $longitude, updatedAt: $updatedAt, madeBy: $madeBy, madeById: $madeById, images: $images)';
}


}

/// @nodoc
abstract mixin class _$TenvioPackageHistoryCopyWith<$Res> implements $TenvioPackageHistoryCopyWith<$Res> {
  factory _$TenvioPackageHistoryCopyWith(_TenvioPackageHistory value, $Res Function(_TenvioPackageHistory) _then) = __$TenvioPackageHistoryCopyWithImpl;
@override @useResult
$Res call({
@JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) TenvioPackageStatus status, double? latitude, double? longitude,@TimestampConverter() DateTime updatedAt, User? madeBy, String? madeById, List<String>? images
});


@override $UserCopyWith<$Res>? get madeBy;

}
/// @nodoc
class __$TenvioPackageHistoryCopyWithImpl<$Res>
    implements _$TenvioPackageHistoryCopyWith<$Res> {
  __$TenvioPackageHistoryCopyWithImpl(this._self, this._then);

  final _TenvioPackageHistory _self;
  final $Res Function(_TenvioPackageHistory) _then;

/// Create a copy of TenvioPackageHistory
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? status = null,Object? latitude = freezed,Object? longitude = freezed,Object? updatedAt = null,Object? madeBy = freezed,Object? madeById = freezed,Object? images = freezed,}) {
  return _then(_TenvioPackageHistory(
status: null == status ? _self.status : status // ignore: cast_nullable_to_non_nullable
as TenvioPackageStatus,latitude: freezed == latitude ? _self.latitude : latitude // ignore: cast_nullable_to_non_nullable
as double?,longitude: freezed == longitude ? _self.longitude : longitude // ignore: cast_nullable_to_non_nullable
as double?,updatedAt: null == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime,madeBy: freezed == madeBy ? _self.madeBy : madeBy // ignore: cast_nullable_to_non_nullable
as User?,madeById: freezed == madeById ? _self.madeById : madeById // ignore: cast_nullable_to_non_nullable
as String?,images: freezed == images ? _self.images : images // ignore: cast_nullable_to_non_nullable
as List<String>?,
  ));
}

/// Create a copy of TenvioPackageHistory
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$UserCopyWith<$Res>? get madeBy {
    if (_self.madeBy == null) {
    return null;
  }

  return $UserCopyWith<$Res>(_self.madeBy!, (value) {
    return _then(_self.copyWith(madeBy: value));
  });
}
}


/// @nodoc
mixin _$TenvioPackageQuantity {

/// [matrixId] is the identifier of the matrix item.
 String get matrixId;/// [matrix] is the matrix item.
 TenvioMatrixItem? get matrix;/// [quantity] is the quantity of the matrix item inside the package.
 int get quantity;
/// Create a copy of TenvioPackageQuantity
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioPackageQuantityCopyWith<TenvioPackageQuantity> get copyWith => _$TenvioPackageQuantityCopyWithImpl<TenvioPackageQuantity>(this as TenvioPackageQuantity, _$identity);

  /// Serializes this TenvioPackageQuantity to a JSON map.
  Map<String, dynamic> toJson();


@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is TenvioPackageQuantity&&(identical(other.matrixId, matrixId) || other.matrixId == matrixId)&&(identical(other.matrix, matrix) || other.matrix == matrix)&&(identical(other.quantity, quantity) || other.quantity == quantity));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,matrixId,matrix,quantity);

@override
String toString() {
  return 'TenvioPackageQuantity(matrixId: $matrixId, matrix: $matrix, quantity: $quantity)';
}


}

/// @nodoc
abstract mixin class $TenvioPackageQuantityCopyWith<$Res>  {
  factory $TenvioPackageQuantityCopyWith(TenvioPackageQuantity value, $Res Function(TenvioPackageQuantity) _then) = _$TenvioPackageQuantityCopyWithImpl;
@useResult
$Res call({
 String matrixId, TenvioMatrixItem? matrix, int quantity
});


$TenvioMatrixItemCopyWith<$Res>? get matrix;

}
/// @nodoc
class _$TenvioPackageQuantityCopyWithImpl<$Res>
    implements $TenvioPackageQuantityCopyWith<$Res> {
  _$TenvioPackageQuantityCopyWithImpl(this._self, this._then);

  final TenvioPackageQuantity _self;
  final $Res Function(TenvioPackageQuantity) _then;

/// Create a copy of TenvioPackageQuantity
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? matrixId = null,Object? matrix = freezed,Object? quantity = null,}) {
  return _then(_self.copyWith(
matrixId: null == matrixId ? _self.matrixId : matrixId // ignore: cast_nullable_to_non_nullable
as String,matrix: freezed == matrix ? _self.matrix : matrix // ignore: cast_nullable_to_non_nullable
as TenvioMatrixItem?,quantity: null == quantity ? _self.quantity : quantity // ignore: cast_nullable_to_non_nullable
as int,
  ));
}
/// Create a copy of TenvioPackageQuantity
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioMatrixItemCopyWith<$Res>? get matrix {
    if (_self.matrix == null) {
    return null;
  }

  return $TenvioMatrixItemCopyWith<$Res>(_self.matrix!, (value) {
    return _then(_self.copyWith(matrix: value));
  });
}
}


/// Adds pattern-matching-related methods to [TenvioPackageQuantity].
extension TenvioPackageQuantityPatterns on TenvioPackageQuantity {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioPackageQuantity value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioPackageQuantity() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioPackageQuantity value)  $default,){
final _that = this;
switch (_that) {
case _TenvioPackageQuantity():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioPackageQuantity value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioPackageQuantity() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String matrixId,  TenvioMatrixItem? matrix,  int quantity)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioPackageQuantity() when $default != null:
return $default(_that.matrixId,_that.matrix,_that.quantity);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String matrixId,  TenvioMatrixItem? matrix,  int quantity)  $default,) {final _that = this;
switch (_that) {
case _TenvioPackageQuantity():
return $default(_that.matrixId,_that.matrix,_that.quantity);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String matrixId,  TenvioMatrixItem? matrix,  int quantity)?  $default,) {final _that = this;
switch (_that) {
case _TenvioPackageQuantity() when $default != null:
return $default(_that.matrixId,_that.matrix,_that.quantity);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioPackageQuantity extends TenvioPackageQuantity {
  const _TenvioPackageQuantity({required this.matrixId, this.matrix, required this.quantity}): super._();
  factory _TenvioPackageQuantity.fromJson(Map<String, dynamic> json) => _$TenvioPackageQuantityFromJson(json);

/// [matrixId] is the identifier of the matrix item.
@override final  String matrixId;
/// [matrix] is the matrix item.
@override final  TenvioMatrixItem? matrix;
/// [quantity] is the quantity of the matrix item inside the package.
@override final  int quantity;

/// Create a copy of TenvioPackageQuantity
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioPackageQuantityCopyWith<_TenvioPackageQuantity> get copyWith => __$TenvioPackageQuantityCopyWithImpl<_TenvioPackageQuantity>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioPackageQuantityToJson(this, );
}

@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is _TenvioPackageQuantity&&(identical(other.matrixId, matrixId) || other.matrixId == matrixId)&&(identical(other.matrix, matrix) || other.matrix == matrix)&&(identical(other.quantity, quantity) || other.quantity == quantity));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,matrixId,matrix,quantity);

@override
String toString() {
  return 'TenvioPackageQuantity(matrixId: $matrixId, matrix: $matrix, quantity: $quantity)';
}


}

/// @nodoc
abstract mixin class _$TenvioPackageQuantityCopyWith<$Res> implements $TenvioPackageQuantityCopyWith<$Res> {
  factory _$TenvioPackageQuantityCopyWith(_TenvioPackageQuantity value, $Res Function(_TenvioPackageQuantity) _then) = __$TenvioPackageQuantityCopyWithImpl;
@override @useResult
$Res call({
 String matrixId, TenvioMatrixItem? matrix, int quantity
});


@override $TenvioMatrixItemCopyWith<$Res>? get matrix;

}
/// @nodoc
class __$TenvioPackageQuantityCopyWithImpl<$Res>
    implements _$TenvioPackageQuantityCopyWith<$Res> {
  __$TenvioPackageQuantityCopyWithImpl(this._self, this._then);

  final _TenvioPackageQuantity _self;
  final $Res Function(_TenvioPackageQuantity) _then;

/// Create a copy of TenvioPackageQuantity
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? matrixId = null,Object? matrix = freezed,Object? quantity = null,}) {
  return _then(_TenvioPackageQuantity(
matrixId: null == matrixId ? _self.matrixId : matrixId // ignore: cast_nullable_to_non_nullable
as String,matrix: freezed == matrix ? _self.matrix : matrix // ignore: cast_nullable_to_non_nullable
as TenvioMatrixItem?,quantity: null == quantity ? _self.quantity : quantity // ignore: cast_nullable_to_non_nullable
as int,
  ));
}

/// Create a copy of TenvioPackageQuantity
/// with the given fields replaced by the non-null parameter values.
@override
@pragma('vm:prefer-inline')
$TenvioMatrixItemCopyWith<$Res>? get matrix {
    if (_self.matrix == null) {
    return null;
  }

  return $TenvioMatrixItemCopyWith<$Res>(_self.matrix!, (value) {
    return _then(_self.copyWith(matrix: value));
  });
}
}


/// @nodoc
mixin _$TenvioRoute {

/// [eta] is the estimated time of arrival of the route, in seconds.
 double? get eta;/// [route] is the ordered list of the identifiers of the packages of the route.
 List<String> get route;
/// Create a copy of TenvioRoute
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioRouteCopyWith<TenvioRoute> get copyWith => _$TenvioRouteCopyWithImpl<TenvioRoute>(this as TenvioRoute, _$identity);

  /// Serializes this TenvioRoute to a JSON map.
  Map<String, dynamic> toJson();


@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is TenvioRoute&&(identical(other.eta, eta) || other.eta == eta)&&const DeepCollectionEquality().equals(other.route, route));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,eta,const DeepCollectionEquality().hash(route));

@override
String toString() {
  return 'TenvioRoute(eta: $eta, route: $route)';
}


}

/// @nodoc
abstract mixin class $TenvioRouteCopyWith<$Res>  {
  factory $TenvioRouteCopyWith(TenvioRoute value, $Res Function(TenvioRoute) _then) = _$TenvioRouteCopyWithImpl;
@useResult
$Res call({
 double? eta, List<String> route
});




}
/// @nodoc
class _$TenvioRouteCopyWithImpl<$Res>
    implements $TenvioRouteCopyWith<$Res> {
  _$TenvioRouteCopyWithImpl(this._self, this._then);

  final TenvioRoute _self;
  final $Res Function(TenvioRoute) _then;

/// Create a copy of TenvioRoute
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? eta = freezed,Object? route = null,}) {
  return _then(_self.copyWith(
eta: freezed == eta ? _self.eta : eta // ignore: cast_nullable_to_non_nullable
as double?,route: null == route ? _self.route : route // ignore: cast_nullable_to_non_nullable
as List<String>,
  ));
}

}


/// Adds pattern-matching-related methods to [TenvioRoute].
extension TenvioRoutePatterns on TenvioRoute {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioRoute value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioRoute() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioRoute value)  $default,){
final _that = this;
switch (_that) {
case _TenvioRoute():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioRoute value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioRoute() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( double? eta,  List<String> route)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioRoute() when $default != null:
return $default(_that.eta,_that.route);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( double? eta,  List<String> route)  $default,) {final _that = this;
switch (_that) {
case _TenvioRoute():
return $default(_that.eta,_that.route);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( double? eta,  List<String> route)?  $default,) {final _that = this;
switch (_that) {
case _TenvioRoute() when $default != null:
return $default(_that.eta,_that.route);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioRoute extends TenvioRoute {
  const _TenvioRoute({this.eta, this.route = const []}): super._();
  factory _TenvioRoute.fromJson(Map<String, dynamic> json) => _$TenvioRouteFromJson(json);

/// [eta] is the estimated time of arrival of the route, in seconds.
@override final  double? eta;
/// [route] is the ordered list of the identifiers of the packages of the route.
@override@JsonKey() final  List<String> route;

/// Create a copy of TenvioRoute
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioRouteCopyWith<_TenvioRoute> get copyWith => __$TenvioRouteCopyWithImpl<_TenvioRoute>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioRouteToJson(this, );
}

@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is _TenvioRoute&&(identical(other.eta, eta) || other.eta == eta)&&const DeepCollectionEquality().equals(other.route, route));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,eta,const DeepCollectionEquality().hash(route));

@override
String toString() {
  return 'TenvioRoute(eta: $eta, route: $route)';
}


}

/// @nodoc
abstract mixin class _$TenvioRouteCopyWith<$Res> implements $TenvioRouteCopyWith<$Res> {
  factory _$TenvioRouteCopyWith(_TenvioRoute value, $Res Function(_TenvioRoute) _then) = __$TenvioRouteCopyWithImpl;
@override @useResult
$Res call({
 double? eta, List<String> route
});




}
/// @nodoc
class __$TenvioRouteCopyWithImpl<$Res>
    implements _$TenvioRouteCopyWith<$Res> {
  __$TenvioRouteCopyWithImpl(this._self, this._then);

  final _TenvioRoute _self;
  final $Res Function(_TenvioRoute) _then;

/// Create a copy of TenvioRoute
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? eta = freezed,Object? route = null,}) {
  return _then(_TenvioRoute(
eta: freezed == eta ? _self.eta : eta // ignore: cast_nullable_to_non_nullable
as double?,route: null == route ? _self.route : route // ignore: cast_nullable_to_non_nullable
as List<String>,
  ));
}


}


/// @nodoc
mixin _$TrackedTenvioPackage {

/// [id] is the unique identifier of the package.
 String? get id;/// [trackingId] is the tracking number of the package.
 String get trackingId;/// [status] is the status of the package.
@JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) TenvioPackageStatus get status;/// [driverName] is the name of the driver handling the package. Only available when the [status] is
/// [TenvioPackageStatus.arrivingSoon].
 String? get driverName;/// [latitude] is the latitude of the package, based on the driver's location. Only available when the [status] is
/// [TenvioPackageStatus.arrivingSoon].
 double? get latitude;/// [longitude] is the longitude of the package, based on the driver's location. Only available when the [status]
/// is [TenvioPackageStatus.arrivingSoon].
 double? get longitude;/// [destinationLatitude] is the latitude of the destination of the package.
 double? get destinationLatitude;/// [destinationLongitude] is the longitude of the destination of the package.
 double? get destinationLongitude;/// [history] is the history of the package.
 List<TenvioPackageHistory> get history;/// [updatedAt] is the date when the package was last updated.
@TimestampConverter() DateTime get updatedAt;
/// Create a copy of TrackedTenvioPackage
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TrackedTenvioPackageCopyWith<TrackedTenvioPackage> get copyWith => _$TrackedTenvioPackageCopyWithImpl<TrackedTenvioPackage>(this as TrackedTenvioPackage, _$identity);

  /// Serializes this TrackedTenvioPackage to a JSON map.
  Map<String, dynamic> toJson();


@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is TrackedTenvioPackage&&(identical(other.id, id) || other.id == id)&&(identical(other.trackingId, trackingId) || other.trackingId == trackingId)&&(identical(other.status, status) || other.status == status)&&(identical(other.driverName, driverName) || other.driverName == driverName)&&(identical(other.latitude, latitude) || other.latitude == latitude)&&(identical(other.longitude, longitude) || other.longitude == longitude)&&(identical(other.destinationLatitude, destinationLatitude) || other.destinationLatitude == destinationLatitude)&&(identical(other.destinationLongitude, destinationLongitude) || other.destinationLongitude == destinationLongitude)&&const DeepCollectionEquality().equals(other.history, history)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,id,trackingId,status,driverName,latitude,longitude,destinationLatitude,destinationLongitude,const DeepCollectionEquality().hash(history),updatedAt);

@override
String toString() {
  return 'TrackedTenvioPackage(id: $id, trackingId: $trackingId, status: $status, driverName: $driverName, latitude: $latitude, longitude: $longitude, destinationLatitude: $destinationLatitude, destinationLongitude: $destinationLongitude, history: $history, updatedAt: $updatedAt)';
}


}

/// @nodoc
abstract mixin class $TrackedTenvioPackageCopyWith<$Res>  {
  factory $TrackedTenvioPackageCopyWith(TrackedTenvioPackage value, $Res Function(TrackedTenvioPackage) _then) = _$TrackedTenvioPackageCopyWithImpl;
@useResult
$Res call({
 String? id, String trackingId,@JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) TenvioPackageStatus status, String? driverName, double? latitude, double? longitude, double? destinationLatitude, double? destinationLongitude, List<TenvioPackageHistory> history,@TimestampConverter() DateTime updatedAt
});




}
/// @nodoc
class _$TrackedTenvioPackageCopyWithImpl<$Res>
    implements $TrackedTenvioPackageCopyWith<$Res> {
  _$TrackedTenvioPackageCopyWithImpl(this._self, this._then);

  final TrackedTenvioPackage _self;
  final $Res Function(TrackedTenvioPackage) _then;

/// Create a copy of TrackedTenvioPackage
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? id = freezed,Object? trackingId = null,Object? status = null,Object? driverName = freezed,Object? latitude = freezed,Object? longitude = freezed,Object? destinationLatitude = freezed,Object? destinationLongitude = freezed,Object? history = null,Object? updatedAt = null,}) {
  return _then(_self.copyWith(
id: freezed == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String?,trackingId: null == trackingId ? _self.trackingId : trackingId // ignore: cast_nullable_to_non_nullable
as String,status: null == status ? _self.status : status // ignore: cast_nullable_to_non_nullable
as TenvioPackageStatus,driverName: freezed == driverName ? _self.driverName : driverName // ignore: cast_nullable_to_non_nullable
as String?,latitude: freezed == latitude ? _self.latitude : latitude // ignore: cast_nullable_to_non_nullable
as double?,longitude: freezed == longitude ? _self.longitude : longitude // ignore: cast_nullable_to_non_nullable
as double?,destinationLatitude: freezed == destinationLatitude ? _self.destinationLatitude : destinationLatitude // ignore: cast_nullable_to_non_nullable
as double?,destinationLongitude: freezed == destinationLongitude ? _self.destinationLongitude : destinationLongitude // ignore: cast_nullable_to_non_nullable
as double?,history: null == history ? _self.history : history // ignore: cast_nullable_to_non_nullable
as List<TenvioPackageHistory>,updatedAt: null == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime,
  ));
}

}


/// Adds pattern-matching-related methods to [TrackedTenvioPackage].
extension TrackedTenvioPackagePatterns on TrackedTenvioPackage {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TrackedTenvioPackage value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TrackedTenvioPackage() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TrackedTenvioPackage value)  $default,){
final _that = this;
switch (_that) {
case _TrackedTenvioPackage():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TrackedTenvioPackage value)?  $default,){
final _that = this;
switch (_that) {
case _TrackedTenvioPackage() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String? id,  String trackingId, @JsonKey(unknownEnumValue: TenvioPackageStatus.unknown)  TenvioPackageStatus status,  String? driverName,  double? latitude,  double? longitude,  double? destinationLatitude,  double? destinationLongitude,  List<TenvioPackageHistory> history, @TimestampConverter()  DateTime updatedAt)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TrackedTenvioPackage() when $default != null:
return $default(_that.id,_that.trackingId,_that.status,_that.driverName,_that.latitude,_that.longitude,_that.destinationLatitude,_that.destinationLongitude,_that.history,_that.updatedAt);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String? id,  String trackingId, @JsonKey(unknownEnumValue: TenvioPackageStatus.unknown)  TenvioPackageStatus status,  String? driverName,  double? latitude,  double? longitude,  double? destinationLatitude,  double? destinationLongitude,  List<TenvioPackageHistory> history, @TimestampConverter()  DateTime updatedAt)  $default,) {final _that = this;
switch (_that) {
case _TrackedTenvioPackage():
return $default(_that.id,_that.trackingId,_that.status,_that.driverName,_that.latitude,_that.longitude,_that.destinationLatitude,_that.destinationLongitude,_that.history,_that.updatedAt);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String? id,  String trackingId, @JsonKey(unknownEnumValue: TenvioPackageStatus.unknown)  TenvioPackageStatus status,  String? driverName,  double? latitude,  double? longitude,  double? destinationLatitude,  double? destinationLongitude,  List<TenvioPackageHistory> history, @TimestampConverter()  DateTime updatedAt)?  $default,) {final _that = this;
switch (_that) {
case _TrackedTenvioPackage() when $default != null:
return $default(_that.id,_that.trackingId,_that.status,_that.driverName,_that.latitude,_that.longitude,_that.destinationLatitude,_that.destinationLongitude,_that.history,_that.updatedAt);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TrackedTenvioPackage extends TrackedTenvioPackage {
  const _TrackedTenvioPackage({this.id, required this.trackingId, @JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) required this.status, this.driverName, this.latitude, this.longitude, this.destinationLatitude, this.destinationLongitude, this.history = const [], @TimestampConverter() required this.updatedAt}): super._();
  factory _TrackedTenvioPackage.fromJson(Map<String, dynamic> json) => _$TrackedTenvioPackageFromJson(json);

/// [id] is the unique identifier of the package.
@override final  String? id;
/// [trackingId] is the tracking number of the package.
@override final  String trackingId;
/// [status] is the status of the package.
@override@JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) final  TenvioPackageStatus status;
/// [driverName] is the name of the driver handling the package. Only available when the [status] is
/// [TenvioPackageStatus.arrivingSoon].
@override final  String? driverName;
/// [latitude] is the latitude of the package, based on the driver's location. Only available when the [status] is
/// [TenvioPackageStatus.arrivingSoon].
@override final  double? latitude;
/// [longitude] is the longitude of the package, based on the driver's location. Only available when the [status]
/// is [TenvioPackageStatus.arrivingSoon].
@override final  double? longitude;
/// [destinationLatitude] is the latitude of the destination of the package.
@override final  double? destinationLatitude;
/// [destinationLongitude] is the longitude of the destination of the package.
@override final  double? destinationLongitude;
/// [history] is the history of the package.
@override@JsonKey() final  List<TenvioPackageHistory> history;
/// [updatedAt] is the date when the package was last updated.
@override@TimestampConverter() final  DateTime updatedAt;

/// Create a copy of TrackedTenvioPackage
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TrackedTenvioPackageCopyWith<_TrackedTenvioPackage> get copyWith => __$TrackedTenvioPackageCopyWithImpl<_TrackedTenvioPackage>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TrackedTenvioPackageToJson(this, );
}

@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is _TrackedTenvioPackage&&(identical(other.id, id) || other.id == id)&&(identical(other.trackingId, trackingId) || other.trackingId == trackingId)&&(identical(other.status, status) || other.status == status)&&(identical(other.driverName, driverName) || other.driverName == driverName)&&(identical(other.latitude, latitude) || other.latitude == latitude)&&(identical(other.longitude, longitude) || other.longitude == longitude)&&(identical(other.destinationLatitude, destinationLatitude) || other.destinationLatitude == destinationLatitude)&&(identical(other.destinationLongitude, destinationLongitude) || other.destinationLongitude == destinationLongitude)&&const DeepCollectionEquality().equals(other.history, history)&&(identical(other.updatedAt, updatedAt) || other.updatedAt == updatedAt));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,id,trackingId,status,driverName,latitude,longitude,destinationLatitude,destinationLongitude,const DeepCollectionEquality().hash(history),updatedAt);

@override
String toString() {
  return 'TrackedTenvioPackage(id: $id, trackingId: $trackingId, status: $status, driverName: $driverName, latitude: $latitude, longitude: $longitude, destinationLatitude: $destinationLatitude, destinationLongitude: $destinationLongitude, history: $history, updatedAt: $updatedAt)';
}


}

/// @nodoc
abstract mixin class _$TrackedTenvioPackageCopyWith<$Res> implements $TrackedTenvioPackageCopyWith<$Res> {
  factory _$TrackedTenvioPackageCopyWith(_TrackedTenvioPackage value, $Res Function(_TrackedTenvioPackage) _then) = __$TrackedTenvioPackageCopyWithImpl;
@override @useResult
$Res call({
 String? id, String trackingId,@JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) TenvioPackageStatus status, String? driverName, double? latitude, double? longitude, double? destinationLatitude, double? destinationLongitude, List<TenvioPackageHistory> history,@TimestampConverter() DateTime updatedAt
});




}
/// @nodoc
class __$TrackedTenvioPackageCopyWithImpl<$Res>
    implements _$TrackedTenvioPackageCopyWith<$Res> {
  __$TrackedTenvioPackageCopyWithImpl(this._self, this._then);

  final _TrackedTenvioPackage _self;
  final $Res Function(_TrackedTenvioPackage) _then;

/// Create a copy of TrackedTenvioPackage
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? id = freezed,Object? trackingId = null,Object? status = null,Object? driverName = freezed,Object? latitude = freezed,Object? longitude = freezed,Object? destinationLatitude = freezed,Object? destinationLongitude = freezed,Object? history = null,Object? updatedAt = null,}) {
  return _then(_TrackedTenvioPackage(
id: freezed == id ? _self.id : id // ignore: cast_nullable_to_non_nullable
as String?,trackingId: null == trackingId ? _self.trackingId : trackingId // ignore: cast_nullable_to_non_nullable
as String,status: null == status ? _self.status : status // ignore: cast_nullable_to_non_nullable
as TenvioPackageStatus,driverName: freezed == driverName ? _self.driverName : driverName // ignore: cast_nullable_to_non_nullable
as String?,latitude: freezed == latitude ? _self.latitude : latitude // ignore: cast_nullable_to_non_nullable
as double?,longitude: freezed == longitude ? _self.longitude : longitude // ignore: cast_nullable_to_non_nullable
as double?,destinationLatitude: freezed == destinationLatitude ? _self.destinationLatitude : destinationLatitude // ignore: cast_nullable_to_non_nullable
as double?,destinationLongitude: freezed == destinationLongitude ? _self.destinationLongitude : destinationLongitude // ignore: cast_nullable_to_non_nullable
as double?,history: null == history ? _self.history : history // ignore: cast_nullable_to_non_nullable
as List<TenvioPackageHistory>,updatedAt: null == updatedAt ? _self.updatedAt : updatedAt // ignore: cast_nullable_to_non_nullable
as DateTime,
  ));
}


}


/// @nodoc
mixin _$TenvioUnregisteredUser {

/// [name] is the name of the customer.
 String? get name;/// [phone] is the phone number of the customer.
 String? get phone;/// [address] is the address of the customer.
 String? get address;/// [latitude] is the latitude of the customer.
 double? get latitude;/// [longitude] is the longitude of the customer.
 double? get longitude;/// [email] is the email of the customer.
 String? get email;/// [addressIsPlusCode] indicates if the [address] is a plus code.
 bool? get addressIsPlusCode;/// [orders] is the list of orders linked to the customer.
 List<TenvioOrder>? get orders;
/// Create a copy of TenvioUnregisteredUser
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioUnregisteredUserCopyWith<TenvioUnregisteredUser> get copyWith => _$TenvioUnregisteredUserCopyWithImpl<TenvioUnregisteredUser>(this as TenvioUnregisteredUser, _$identity);

  /// Serializes this TenvioUnregisteredUser to a JSON map.
  Map<String, dynamic> toJson();


@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is TenvioUnregisteredUser&&(identical(other.name, name) || other.name == name)&&(identical(other.phone, phone) || other.phone == phone)&&(identical(other.address, address) || other.address == address)&&(identical(other.latitude, latitude) || other.latitude == latitude)&&(identical(other.longitude, longitude) || other.longitude == longitude)&&(identical(other.email, email) || other.email == email)&&(identical(other.addressIsPlusCode, addressIsPlusCode) || other.addressIsPlusCode == addressIsPlusCode)&&const DeepCollectionEquality().equals(other.orders, orders));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,name,phone,address,latitude,longitude,email,addressIsPlusCode,const DeepCollectionEquality().hash(orders));

@override
String toString() {
  return 'TenvioUnregisteredUser(name: $name, phone: $phone, address: $address, latitude: $latitude, longitude: $longitude, email: $email, addressIsPlusCode: $addressIsPlusCode, orders: $orders)';
}


}

/// @nodoc
abstract mixin class $TenvioUnregisteredUserCopyWith<$Res>  {
  factory $TenvioUnregisteredUserCopyWith(TenvioUnregisteredUser value, $Res Function(TenvioUnregisteredUser) _then) = _$TenvioUnregisteredUserCopyWithImpl;
@useResult
$Res call({
 String? name, String? phone, String? address, double? latitude, double? longitude, String? email, bool? addressIsPlusCode, List<TenvioOrder>? orders
});




}
/// @nodoc
class _$TenvioUnregisteredUserCopyWithImpl<$Res>
    implements $TenvioUnregisteredUserCopyWith<$Res> {
  _$TenvioUnregisteredUserCopyWithImpl(this._self, this._then);

  final TenvioUnregisteredUser _self;
  final $Res Function(TenvioUnregisteredUser) _then;

/// Create a copy of TenvioUnregisteredUser
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? name = freezed,Object? phone = freezed,Object? address = freezed,Object? latitude = freezed,Object? longitude = freezed,Object? email = freezed,Object? addressIsPlusCode = freezed,Object? orders = freezed,}) {
  return _then(_self.copyWith(
name: freezed == name ? _self.name : name // ignore: cast_nullable_to_non_nullable
as String?,phone: freezed == phone ? _self.phone : phone // ignore: cast_nullable_to_non_nullable
as String?,address: freezed == address ? _self.address : address // ignore: cast_nullable_to_non_nullable
as String?,latitude: freezed == latitude ? _self.latitude : latitude // ignore: cast_nullable_to_non_nullable
as double?,longitude: freezed == longitude ? _self.longitude : longitude // ignore: cast_nullable_to_non_nullable
as double?,email: freezed == email ? _self.email : email // ignore: cast_nullable_to_non_nullable
as String?,addressIsPlusCode: freezed == addressIsPlusCode ? _self.addressIsPlusCode : addressIsPlusCode // ignore: cast_nullable_to_non_nullable
as bool?,orders: freezed == orders ? _self.orders : orders // ignore: cast_nullable_to_non_nullable
as List<TenvioOrder>?,
  ));
}

}


/// Adds pattern-matching-related methods to [TenvioUnregisteredUser].
extension TenvioUnregisteredUserPatterns on TenvioUnregisteredUser {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioUnregisteredUser value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioUnregisteredUser() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioUnregisteredUser value)  $default,){
final _that = this;
switch (_that) {
case _TenvioUnregisteredUser():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioUnregisteredUser value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioUnregisteredUser() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String? name,  String? phone,  String? address,  double? latitude,  double? longitude,  String? email,  bool? addressIsPlusCode,  List<TenvioOrder>? orders)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioUnregisteredUser() when $default != null:
return $default(_that.name,_that.phone,_that.address,_that.latitude,_that.longitude,_that.email,_that.addressIsPlusCode,_that.orders);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String? name,  String? phone,  String? address,  double? latitude,  double? longitude,  String? email,  bool? addressIsPlusCode,  List<TenvioOrder>? orders)  $default,) {final _that = this;
switch (_that) {
case _TenvioUnregisteredUser():
return $default(_that.name,_that.phone,_that.address,_that.latitude,_that.longitude,_that.email,_that.addressIsPlusCode,_that.orders);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String? name,  String? phone,  String? address,  double? latitude,  double? longitude,  String? email,  bool? addressIsPlusCode,  List<TenvioOrder>? orders)?  $default,) {final _that = this;
switch (_that) {
case _TenvioUnregisteredUser() when $default != null:
return $default(_that.name,_that.phone,_that.address,_that.latitude,_that.longitude,_that.email,_that.addressIsPlusCode,_that.orders);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioUnregisteredUser extends TenvioUnregisteredUser {
  const _TenvioUnregisteredUser({this.name, this.phone, this.address, this.latitude, this.longitude, this.email, this.addressIsPlusCode, this.orders}): super._();
  factory _TenvioUnregisteredUser.fromJson(Map<String, dynamic> json) => _$TenvioUnregisteredUserFromJson(json);

/// [name] is the name of the customer.
@override final  String? name;
/// [phone] is the phone number of the customer.
@override final  String? phone;
/// [address] is the address of the customer.
@override final  String? address;
/// [latitude] is the latitude of the customer.
@override final  double? latitude;
/// [longitude] is the longitude of the customer.
@override final  double? longitude;
/// [email] is the email of the customer.
@override final  String? email;
/// [addressIsPlusCode] indicates if the [address] is a plus code.
@override final  bool? addressIsPlusCode;
/// [orders] is the list of orders linked to the customer.
@override final  List<TenvioOrder>? orders;

/// Create a copy of TenvioUnregisteredUser
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioUnregisteredUserCopyWith<_TenvioUnregisteredUser> get copyWith => __$TenvioUnregisteredUserCopyWithImpl<_TenvioUnregisteredUser>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioUnregisteredUserToJson(this, );
}

@override
bool operator ==(Object other) {
  return identical(this, other) || (other.runtimeType == runtimeType&&other is _TenvioUnregisteredUser&&(identical(other.name, name) || other.name == name)&&(identical(other.phone, phone) || other.phone == phone)&&(identical(other.address, address) || other.address == address)&&(identical(other.latitude, latitude) || other.latitude == latitude)&&(identical(other.longitude, longitude) || other.longitude == longitude)&&(identical(other.email, email) || other.email == email)&&(identical(other.addressIsPlusCode, addressIsPlusCode) || other.addressIsPlusCode == addressIsPlusCode)&&const DeepCollectionEquality().equals(other.orders, orders));
}

@JsonKey(includeFromJson: false, includeToJson: false)
@override
int get hashCode => Object.hash(runtimeType,name,phone,address,latitude,longitude,email,addressIsPlusCode,const DeepCollectionEquality().hash(orders));

@override
String toString() {
  return 'TenvioUnregisteredUser(name: $name, phone: $phone, address: $address, latitude: $latitude, longitude: $longitude, email: $email, addressIsPlusCode: $addressIsPlusCode, orders: $orders)';
}


}

/// @nodoc
abstract mixin class _$TenvioUnregisteredUserCopyWith<$Res> implements $TenvioUnregisteredUserCopyWith<$Res> {
  factory _$TenvioUnregisteredUserCopyWith(_TenvioUnregisteredUser value, $Res Function(_TenvioUnregisteredUser) _then) = __$TenvioUnregisteredUserCopyWithImpl;
@override @useResult
$Res call({
 String? name, String? phone, String? address, double? latitude, double? longitude, String? email, bool? addressIsPlusCode, List<TenvioOrder>? orders
});




}
/// @nodoc
class __$TenvioUnregisteredUserCopyWithImpl<$Res>
    implements _$TenvioUnregisteredUserCopyWith<$Res> {
  __$TenvioUnregisteredUserCopyWithImpl(this._self, this._then);

  final _TenvioUnregisteredUser _self;
  final $Res Function(_TenvioUnregisteredUser) _then;

/// Create a copy of TenvioUnregisteredUser
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? name = freezed,Object? phone = freezed,Object? address = freezed,Object? latitude = freezed,Object? longitude = freezed,Object? email = freezed,Object? addressIsPlusCode = freezed,Object? orders = freezed,}) {
  return _then(_TenvioUnregisteredUser(
name: freezed == name ? _self.name : name // ignore: cast_nullable_to_non_nullable
as String?,phone: freezed == phone ? _self.phone : phone // ignore: cast_nullable_to_non_nullable
as String?,address: freezed == address ? _self.address : address // ignore: cast_nullable_to_non_nullable
as String?,latitude: freezed == latitude ? _self.latitude : latitude // ignore: cast_nullable_to_non_nullable
as double?,longitude: freezed == longitude ? _self.longitude : longitude // ignore: cast_nullable_to_non_nullable
as double?,email: freezed == email ? _self.email : email // ignore: cast_nullable_to_non_nullable
as String?,addressIsPlusCode: freezed == addressIsPlusCode ? _self.addressIsPlusCode : addressIsPlusCode // ignore: cast_nullable_to_non_nullable
as bool?,orders: freezed == orders ? _self.orders : orders // ignore: cast_nullable_to_non_nullable
as List<TenvioOrder>?,
  ));
}


}


/// @nodoc
mixin _$TenvioUnregisteredUserInput {

/// [name] is the name of the customer. Defaults to an empty string.
 String get name;/// [name] is the name of the customer. Defaults to an empty string.
 set name(String value);/// [phone] is the phone number of the customer.
 String? get phone;/// [phone] is the phone number of the customer.
 set phone(String? value);/// [address] is the address of the customer.
 String? get address;/// [address] is the address of the customer.
 set address(String? value);/// [latitude] is the latitude of the customer.
 double? get latitude;/// [latitude] is the latitude of the customer.
 set latitude(double? value);/// [longitude] is the longitude of the customer.
 double? get longitude;/// [longitude] is the longitude of the customer.
 set longitude(double? value);/// [email] is the email of the customer. Defaults to an empty string.
 String get email;/// [email] is the email of the customer. Defaults to an empty string.
 set email(String value);/// [addressIsPlusCode] indicates if the [address] is a plus code. Defaults to `false`.
 bool get addressIsPlusCode;/// [addressIsPlusCode] indicates if the [address] is a plus code. Defaults to `false`.
 set addressIsPlusCode(bool value);
/// Create a copy of TenvioUnregisteredUserInput
/// with the given fields replaced by the non-null parameter values.
@JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
$TenvioUnregisteredUserInputCopyWith<TenvioUnregisteredUserInput> get copyWith => _$TenvioUnregisteredUserInputCopyWithImpl<TenvioUnregisteredUserInput>(this as TenvioUnregisteredUserInput, _$identity);

  /// Serializes this TenvioUnregisteredUserInput to a JSON map.
  Map<String, dynamic> toJson();




@override
String toString() {
  return 'TenvioUnregisteredUserInput(name: $name, phone: $phone, address: $address, latitude: $latitude, longitude: $longitude, email: $email, addressIsPlusCode: $addressIsPlusCode)';
}


}

/// @nodoc
abstract mixin class $TenvioUnregisteredUserInputCopyWith<$Res>  {
  factory $TenvioUnregisteredUserInputCopyWith(TenvioUnregisteredUserInput value, $Res Function(TenvioUnregisteredUserInput) _then) = _$TenvioUnregisteredUserInputCopyWithImpl;
@useResult
$Res call({
 String name, String? phone, String? address, double? latitude, double? longitude, String email, bool addressIsPlusCode
});




}
/// @nodoc
class _$TenvioUnregisteredUserInputCopyWithImpl<$Res>
    implements $TenvioUnregisteredUserInputCopyWith<$Res> {
  _$TenvioUnregisteredUserInputCopyWithImpl(this._self, this._then);

  final TenvioUnregisteredUserInput _self;
  final $Res Function(TenvioUnregisteredUserInput) _then;

/// Create a copy of TenvioUnregisteredUserInput
/// with the given fields replaced by the non-null parameter values.
@pragma('vm:prefer-inline') @override $Res call({Object? name = null,Object? phone = freezed,Object? address = freezed,Object? latitude = freezed,Object? longitude = freezed,Object? email = null,Object? addressIsPlusCode = null,}) {
  return _then(_self.copyWith(
name: null == name ? _self.name : name // ignore: cast_nullable_to_non_nullable
as String,phone: freezed == phone ? _self.phone : phone // ignore: cast_nullable_to_non_nullable
as String?,address: freezed == address ? _self.address : address // ignore: cast_nullable_to_non_nullable
as String?,latitude: freezed == latitude ? _self.latitude : latitude // ignore: cast_nullable_to_non_nullable
as double?,longitude: freezed == longitude ? _self.longitude : longitude // ignore: cast_nullable_to_non_nullable
as double?,email: null == email ? _self.email : email // ignore: cast_nullable_to_non_nullable
as String,addressIsPlusCode: null == addressIsPlusCode ? _self.addressIsPlusCode : addressIsPlusCode // ignore: cast_nullable_to_non_nullable
as bool,
  ));
}

}


/// Adds pattern-matching-related methods to [TenvioUnregisteredUserInput].
extension TenvioUnregisteredUserInputPatterns on TenvioUnregisteredUserInput {
/// A variant of `map` that fallback to returning `orElse`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeMap<TResult extends Object?>(TResult Function( _TenvioUnregisteredUserInput value)?  $default,{required TResult orElse(),}){
final _that = this;
switch (_that) {
case _TenvioUnregisteredUserInput() when $default != null:
return $default(_that);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// Callbacks receives the raw object, upcasted.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case final Subclass2 value:
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult map<TResult extends Object?>(TResult Function( _TenvioUnregisteredUserInput value)  $default,){
final _that = this;
switch (_that) {
case _TenvioUnregisteredUserInput():
return $default(_that);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `map` that fallback to returning `null`.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case final Subclass value:
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? mapOrNull<TResult extends Object?>(TResult? Function( _TenvioUnregisteredUserInput value)?  $default,){
final _that = this;
switch (_that) {
case _TenvioUnregisteredUserInput() when $default != null:
return $default(_that);case _:
  return null;

}
}
/// A variant of `when` that fallback to an `orElse` callback.
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return orElse();
/// }
/// ```

@optionalTypeArgs TResult maybeWhen<TResult extends Object?>(TResult Function( String name,  String? phone,  String? address,  double? latitude,  double? longitude,  String email,  bool addressIsPlusCode)?  $default,{required TResult orElse(),}) {final _that = this;
switch (_that) {
case _TenvioUnregisteredUserInput() when $default != null:
return $default(_that.name,_that.phone,_that.address,_that.latitude,_that.longitude,_that.email,_that.addressIsPlusCode);case _:
  return orElse();

}
}
/// A `switch`-like method, using callbacks.
///
/// As opposed to `map`, this offers destructuring.
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case Subclass2(:final field2):
///     return ...;
/// }
/// ```

@optionalTypeArgs TResult when<TResult extends Object?>(TResult Function( String name,  String? phone,  String? address,  double? latitude,  double? longitude,  String email,  bool addressIsPlusCode)  $default,) {final _that = this;
switch (_that) {
case _TenvioUnregisteredUserInput():
return $default(_that.name,_that.phone,_that.address,_that.latitude,_that.longitude,_that.email,_that.addressIsPlusCode);case _:
  throw StateError('Unexpected subclass');

}
}
/// A variant of `when` that fallback to returning `null`
///
/// It is equivalent to doing:
/// ```dart
/// switch (sealedClass) {
///   case Subclass(:final field):
///     return ...;
///   case _:
///     return null;
/// }
/// ```

@optionalTypeArgs TResult? whenOrNull<TResult extends Object?>(TResult? Function( String name,  String? phone,  String? address,  double? latitude,  double? longitude,  String email,  bool addressIsPlusCode)?  $default,) {final _that = this;
switch (_that) {
case _TenvioUnregisteredUserInput() when $default != null:
return $default(_that.name,_that.phone,_that.address,_that.latitude,_that.longitude,_that.email,_that.addressIsPlusCode);case _:
  return null;

}
}

}

/// @nodoc
@JsonSerializable()

class _TenvioUnregisteredUserInput extends TenvioUnregisteredUserInput {
   _TenvioUnregisteredUserInput({this.name = '', this.phone, this.address, this.latitude, this.longitude, this.email = '', this.addressIsPlusCode = false}): super._();
  factory _TenvioUnregisteredUserInput.fromJson(Map<String, dynamic> json) => _$TenvioUnregisteredUserInputFromJson(json);

/// [name] is the name of the customer. Defaults to an empty string.
@override@JsonKey()  String name;
/// [phone] is the phone number of the customer.
@override  String? phone;
/// [address] is the address of the customer.
@override  String? address;
/// [latitude] is the latitude of the customer.
@override  double? latitude;
/// [longitude] is the longitude of the customer.
@override  double? longitude;
/// [email] is the email of the customer. Defaults to an empty string.
@override@JsonKey()  String email;
/// [addressIsPlusCode] indicates if the [address] is a plus code. Defaults to `false`.
@override@JsonKey()  bool addressIsPlusCode;

/// Create a copy of TenvioUnregisteredUserInput
/// with the given fields replaced by the non-null parameter values.
@override @JsonKey(includeFromJson: false, includeToJson: false)
@pragma('vm:prefer-inline')
_$TenvioUnregisteredUserInputCopyWith<_TenvioUnregisteredUserInput> get copyWith => __$TenvioUnregisteredUserInputCopyWithImpl<_TenvioUnregisteredUserInput>(this, _$identity);

@override
Map<String, dynamic> toJson() {
  return _$TenvioUnregisteredUserInputToJson(this, );
}



@override
String toString() {
  return 'TenvioUnregisteredUserInput(name: $name, phone: $phone, address: $address, latitude: $latitude, longitude: $longitude, email: $email, addressIsPlusCode: $addressIsPlusCode)';
}


}

/// @nodoc
abstract mixin class _$TenvioUnregisteredUserInputCopyWith<$Res> implements $TenvioUnregisteredUserInputCopyWith<$Res> {
  factory _$TenvioUnregisteredUserInputCopyWith(_TenvioUnregisteredUserInput value, $Res Function(_TenvioUnregisteredUserInput) _then) = __$TenvioUnregisteredUserInputCopyWithImpl;
@override @useResult
$Res call({
 String name, String? phone, String? address, double? latitude, double? longitude, String email, bool addressIsPlusCode
});




}
/// @nodoc
class __$TenvioUnregisteredUserInputCopyWithImpl<$Res>
    implements _$TenvioUnregisteredUserInputCopyWith<$Res> {
  __$TenvioUnregisteredUserInputCopyWithImpl(this._self, this._then);

  final _TenvioUnregisteredUserInput _self;
  final $Res Function(_TenvioUnregisteredUserInput) _then;

/// Create a copy of TenvioUnregisteredUserInput
/// with the given fields replaced by the non-null parameter values.
@override @pragma('vm:prefer-inline') $Res call({Object? name = null,Object? phone = freezed,Object? address = freezed,Object? latitude = freezed,Object? longitude = freezed,Object? email = null,Object? addressIsPlusCode = null,}) {
  return _then(_TenvioUnregisteredUserInput(
name: null == name ? _self.name : name // ignore: cast_nullable_to_non_nullable
as String,phone: freezed == phone ? _self.phone : phone // ignore: cast_nullable_to_non_nullable
as String?,address: freezed == address ? _self.address : address // ignore: cast_nullable_to_non_nullable
as String?,latitude: freezed == latitude ? _self.latitude : latitude // ignore: cast_nullable_to_non_nullable
as double?,longitude: freezed == longitude ? _self.longitude : longitude // ignore: cast_nullable_to_non_nullable
as double?,email: null == email ? _self.email : email // ignore: cast_nullable_to_non_nullable
as String,addressIsPlusCode: null == addressIsPlusCode ? _self.addressIsPlusCode : addressIsPlusCode // ignore: cast_nullable_to_non_nullable
as bool,
  ));
}


}

// dart format on
