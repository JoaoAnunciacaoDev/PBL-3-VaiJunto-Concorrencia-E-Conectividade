// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

interface IVaiJuntoEscrowView {
    function getSegmentParticipation(bytes32 itineraryId, uint256 segmentIndex)
        external
        view
        returns (
            address passenger,
            address driver,
            uint8 itineraryStatus,
            uint8 segmentStatus
        );
}

/// @notice Registro público append-only de avaliações, no-shows, cancelamentos e denúncias.
contract VaiJuntoReputation {
    enum RecordType {
        PASSENGER_TO_DRIVER,
        DRIVER_TO_PASSENGER,
        NO_SHOW,
        LATE_CANCELLATION,
        COMPLAINT,
        DRIVER_CANCELLATION
    }

    struct ReputationRecord {
        uint256 id;
        bytes32 itineraryId;
        uint256 segmentIndex;
        address author;
        address target;
        RecordType recordType;
        uint8 score;
        string comment;
        uint256 timestamp;
    }

    struct ReputationSummary {
        uint256 totalRatings;
        uint256 scoreSum;
        uint256 noShowCount;
        uint256 lateCancelledCount;
        uint256 complaintCount;
        uint256 driverCancelledCount;
    }

    uint8 private constant SEGMENT_STATUS_COMPLETED = 1;
    uint8 private constant SEGMENT_STATUS_NO_SHOW = 2;

    address public owner;
    address public escrow;
    uint256 public nextRecordId = 1;

    mapping(address => ReputationRecord[]) private targetRecords;
    mapping(address => ReputationSummary) private summaries;
    mapping(bytes32 => bool) public recordedAction;

    event EscrowUpdated(address indexed escrow);
    event ReputationRecorded(
        uint256 indexed id,
        bytes32 indexed itineraryId,
        uint256 segmentIndex,
        address indexed target,
        address author,
        RecordType recordType,
        uint8 score,
        string comment,
        uint256 timestamp
    );

    modifier onlyOwner() {
        require(msg.sender == owner, "Only owner");
        _;
    }

    modifier onlyEscrow() {
        require(msg.sender == escrow && escrow != address(0), "Only escrow");
        _;
    }

    constructor() {
        owner = msg.sender;
    }

    function setEscrow(address _escrow) external onlyOwner {
        require(_escrow != address(0), "Invalid escrow");
        escrow = _escrow;
        emit EscrowUpdated(_escrow);
    }

    function rateDriver(
        bytes32 itineraryId,
        uint256 segmentIndex,
        uint8 score,
        string calldata comment
    ) external {
        require(escrow != address(0), "Escrow not set");
        require(score >= 1 && score <= 5, "Score must be 1-5");

        (address passenger, address driver, , uint8 segStatus) =
            IVaiJuntoEscrowView(escrow).getSegmentParticipation(itineraryId, segmentIndex);
        require(passenger != address(0) && driver != address(0), "Itinerary not found");
        require(msg.sender == passenger, "Only itinerary passenger");
        require(segStatus == SEGMENT_STATUS_COMPLETED, "Segment not completed");

        bytes32 actionKey = keccak256(
            abi.encodePacked(itineraryId, segmentIndex, msg.sender, uint8(RecordType.PASSENGER_TO_DRIVER))
        );
        require(!recordedAction[actionKey], "Already rated");
        recordedAction[actionKey] = true;

        _appendRecord(
            itineraryId,
            segmentIndex,
            msg.sender,
            driver,
            RecordType.PASSENGER_TO_DRIVER,
            score,
            comment
        );
    }

    function ratePassenger(
        bytes32 itineraryId,
        uint256 segmentIndex,
        uint8 score,
        string calldata comment
    ) external {
        require(escrow != address(0), "Escrow not set");
        require(score >= 1 && score <= 5, "Score must be 1-5");

        (address passenger, address driver, , uint8 segStatus) =
            IVaiJuntoEscrowView(escrow).getSegmentParticipation(itineraryId, segmentIndex);
        require(passenger != address(0) && driver != address(0), "Itinerary not found");
        require(msg.sender == driver, "Only segment driver");
        require(
            segStatus == SEGMENT_STATUS_COMPLETED || segStatus == SEGMENT_STATUS_NO_SHOW,
            "Segment not finished"
        );

        bytes32 actionKey = keccak256(
            abi.encodePacked(itineraryId, segmentIndex, msg.sender, uint8(RecordType.DRIVER_TO_PASSENGER))
        );
        require(!recordedAction[actionKey], "Already rated");
        recordedAction[actionKey] = true;

        _appendRecord(
            itineraryId,
            segmentIndex,
            msg.sender,
            passenger,
            RecordType.DRIVER_TO_PASSENGER,
            score,
            comment
        );
    }

    function fileComplaint(
        bytes32 itineraryId,
        uint256 segmentIndex,
        address target,
        string calldata comment
    ) external {
        require(escrow != address(0), "Escrow not set");
        require(bytes(comment).length > 0, "Comment required");
        require(target != address(0) && target != msg.sender, "Invalid target");

        (address passenger, address driver, , ) =
            IVaiJuntoEscrowView(escrow).getSegmentParticipation(itineraryId, segmentIndex);
        require(passenger != address(0) && driver != address(0), "Itinerary not found");

        bool validRelation = (msg.sender == passenger && target == driver) ||
            (msg.sender == driver && target == passenger);
        require(validRelation, "No trip relationship");

        bytes32 actionKey = keccak256(
            abi.encodePacked(itineraryId, segmentIndex, msg.sender, target, uint8(RecordType.COMPLAINT))
        );
        require(!recordedAction[actionKey], "Complaint already filed");
        recordedAction[actionKey] = true;

        _appendRecord(
            itineraryId,
            segmentIndex,
            msg.sender,
            target,
            RecordType.COMPLAINT,
            0,
            comment
        );
    }

    function recordSystemEvent(
        bytes32 itineraryId,
        uint256 segmentIndex,
        address author,
        address target,
        RecordType recordType,
        string calldata comment
    ) external onlyEscrow {
        require(target != address(0), "Invalid target");
        require(
            recordType == RecordType.NO_SHOW ||
                recordType == RecordType.LATE_CANCELLATION ||
                recordType == RecordType.DRIVER_CANCELLATION,
            "Invalid system record type"
        );
        _appendRecord(itineraryId, segmentIndex, author, target, recordType, 0, comment);
    }

    function getSummary(address user) external view returns (ReputationSummary memory) {
        return summaries[user];
    }

    function getRecordCount(address user) external view returns (uint256) {
        return targetRecords[user].length;
    }

    function getRecords(address user) external view returns (ReputationRecord[] memory) {
        return targetRecords[user];
    }

    function _appendRecord(
        bytes32 itineraryId,
        uint256 segmentIndex,
        address author,
        address target,
        RecordType recordType,
        uint8 score,
        string memory comment
    ) internal {
        uint256 recordId = nextRecordId++;
        targetRecords[target].push(
            ReputationRecord({
                id: recordId,
                itineraryId: itineraryId,
                segmentIndex: segmentIndex,
                author: author,
                target: target,
                recordType: recordType,
                score: score,
                comment: comment,
                timestamp: block.timestamp
            })
        );

        ReputationSummary storage sum = summaries[target];
        if (recordType == RecordType.PASSENGER_TO_DRIVER || recordType == RecordType.DRIVER_TO_PASSENGER) {
            sum.totalRatings += 1;
            sum.scoreSum += score;
        } else if (recordType == RecordType.NO_SHOW) {
            sum.noShowCount += 1;
        } else if (recordType == RecordType.LATE_CANCELLATION) {
            sum.lateCancelledCount += 1;
        } else if (recordType == RecordType.COMPLAINT) {
            sum.complaintCount += 1;
        } else if (recordType == RecordType.DRIVER_CANCELLATION) {
            sum.driverCancelledCount += 1;
        }

        emit ReputationRecorded(
            recordId,
            itineraryId,
            segmentIndex,
            target,
            author,
            recordType,
            score,
            comment,
            block.timestamp
        );
    }
}
