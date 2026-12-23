/// Tenvio (Pick & Pack) models for the Layrz platform.
///
/// Tenvio is the logistics and warehouse module of Layrz. This library groups the entities the Tenvio apps work with:
/// the catalog ([TenvioMatrixItem] and its physical [TenvioItem]), orders ([TenvioOrder]), packages
/// ([TenvioPackage], [TrackedTenvioPackage], [TenvioPackageHistory]), dispatch guides ([TenvioDispatchGuide],
/// [TenvioRoute]), drivers ([TenvioDriver], [TenvioHomeDriverItem]), the monitors' access ([TenvioMonitorAccess]) and
/// the destination of a user ([TenvioDestinationSetup], [TenvioUnregisteredUser]). It also provides their enums
/// (statuses, item location, destination type, property data type and label format).
///
/// Every entity has a mutable `*Input` counterpart (an `@unfreezed` class) with a `save` caller, and the entities expose
/// the API callers used by the Tenvio apps: fetch, delete, workflow actions (initialize, start packing, load, close,
/// start loading, start validation) and label generation. Authentication is carried solely via the connector's
/// `Authorization` header, an `apiToken` variable is never sent. Every operation requires the `appId`, except
/// [TenvioPackage.track] where it is optional.
///
/// The callers of the driver app flow (confirm, departure, finish, deliver, drop off failed, returned, set active, route
/// optimization, drivers home and driver login) are not part of this library yet.
library;

import 'package:collection/collection.dart';
import 'package:flutter/widgets.dart' show Color, IconData;
import 'package:flutter_material_design_icons/flutter_material_design_icons.dart' show MdiIcons;
import 'package:freezed_annotation/freezed_annotation.dart';
import 'package:layrz_logging/layrz_logging.dart';
import 'package:layrz_sdk/src/api/api.dart';
import 'package:layrz_sdk/src/app/app.dart';
import 'package:layrz_sdk/src/asset/asset.dart';
import 'package:layrz_sdk/src/avatar/avatar.dart';
import 'package:layrz_sdk/src/converters/converters.dart';
import 'package:layrz_sdk/src/device/device.dart';
import 'package:layrz_sdk/src/token/token.dart';
import 'package:layrz_sdk/src/users/users.dart';
import 'package:layrz_sdk/src/utils/utils.dart';

part 'tenvio.freezed.dart';
part 'tenvio.g.dart';

part 'src/internal.dart';

part 'src/enums/dispatch_guide_status.dart';
part 'src/enums/destination_type.dart';
part 'src/enums/item_location.dart';
part 'src/enums/item_status.dart';
part 'src/enums/label_format.dart';
part 'src/enums/order_photo_status.dart';
part 'src/enums/order_status.dart';
part 'src/enums/package_status.dart';
part 'src/enums/property_data_type.dart';

part 'src/custom_property.dart';
part 'src/destination_setup.dart';
part 'src/dispatch_guide.dart';
part 'src/dispatch_guide_input.dart';
part 'src/driver.dart';
part 'src/home_driver_item.dart';
part 'src/item.dart';
part 'src/item_input.dart';
part 'src/item_quantity.dart';
part 'src/matrix_item.dart';
part 'src/monitor_access.dart';
part 'src/order.dart';
part 'src/order_input.dart';
part 'src/order_photos.dart';
part 'src/package.dart';
part 'src/package_history.dart';
part 'src/package_quantity.dart';
part 'src/route.dart';
part 'src/tracked_package.dart';
part 'src/unregistered_user.dart';
