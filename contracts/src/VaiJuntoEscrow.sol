// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

interface IVaiJuntoToken {
    function transfer(address to, uint256 amount) external returns (bool);
    function transferFrom(address from, address to, uint256 amount) external returns (bool);
}

interface IVaiJuntoReputationSystem {
    function recordSystemEvent(
        bytes32 itineraryId,
        uint256 segmentIndex,
        address author,
        address target,
        uint8 recordType,
        string calldata comment
    ) external;
}

/// @notice Escrow multitrecho com liquidação tudo-ou-nada e regras de cancelamento na rede.
contract VaiJuntoEscrow {
    enum ItineraryStatus {
        NONE,
        ACTIVE,
        SETTLED,
        CANCELLED_BY_PASSENGER,
        CANCELLED_BY_DRIVER,
        NO_SHOW
    }

    enum SegmentStatus {
        PENDING,
        COMPLETED,
        NO_SHOW
    }

    struct SegmentInput {
        bytes32 segmentId;
        address driver;
        address company;
        uint256 priceCents;
        uint256 departureAt;
    }

    struct SegmentState {
        bytes32 segmentId;
        address driver;
        address company;
        uint256 priceCents;
        uint256 departureAt;
        SegmentStatus status;
        uint256 completedAt;
    }

    struct Itinerary {
        bytes32 id;
        address passenger;
        uint256 totalAmount;
        uint256 earliestDeparture;
        uint256 completedSegments;
        uint256 segmentCount;
        ItineraryStatus status;
        uint256 createdAt;
    }

    uint8 private constant REP_NO_SHOW = 2;
    uint8 private constant REP_LATE_CANCELLATION = 3;
    uint8 private constant REP_DRIVER_CANCELLATION = 5;

    IVaiJuntoToken public immutable token;
    IVaiJuntoReputationSystem public immutable reputation;

    mapping(bytes32 => Itinerary) private itineraries;
    mapping(bytes32 => SegmentState[]) private itinerarySegments;

    event ItineraryCreated(
        bytes32 indexed itineraryId,
        address indexed passenger,
        uint256 totalAmount,
        uint256 segmentCount
    );
    event SegmentCompleted(
        bytes32 indexed itineraryId,
        uint256 indexed segmentIndex,
        address indexed driver,
        uint256 completedAt
    );
    event ItinerarySettled(bytes32 indexed itineraryId, uint256 totalAmount);
    event ItineraryCancelledByPassenger(
        bytes32 indexed itineraryId,
        address indexed passenger,
        uint256 refundedAmount,
        uint256 retainedAmount
    );
    event ItineraryCancelledByDriver(
        bytes32 indexed itineraryId,
        uint256 indexed segmentIndex,
        address indexed driver,
        uint256 refundedAmount
    );
    event NoShowReported(
        bytes32 indexed itineraryId,
        uint256 indexed segmentIndex,
        address indexed driver,
        address passenger,
        uint256 driverPaid,
        uint256 passengerRefunded
    );

    constructor(address _token, address _reputation) {
        require(_token != address(0) && _reputation != address(0), "Invalid dependency");
        token = IVaiJuntoToken(_token);
        reputation = IVaiJuntoReputationSystem(_reputation);
    }

    function createItinerary(bytes32 itineraryId, SegmentInput[] calldata segments) external {
        require(itineraryId != bytes32(0), "Invalid itineraryId");
        require(itineraries[itineraryId].status == ItineraryStatus.NONE, "Itinerary already exists");
        require(segments.length > 0, "No segments");

        uint256 totalAmount = 0;
        uint256 earliestDeparture = type(uint256).max;

        SegmentState[] storage storedSegments = itinerarySegments[itineraryId];
        for (uint256 i = 0; i < segments.length; i++) {
            SegmentInput calldata seg = segments[i];
            require(seg.segmentId != bytes32(0), "Invalid segmentId");
            require(seg.driver != address(0), "Invalid driver");
            require(seg.priceCents > 0, "Invalid price");
            require(seg.departureAt > 0, "Invalid departure");

            totalAmount += seg.priceCents;
            if (seg.departureAt < earliestDeparture) {
                earliestDeparture = seg.departureAt;
            }

            storedSegments.push(
                SegmentState({
                    segmentId: seg.segmentId,
                    driver: seg.driver,
                    company: seg.company,
                    priceCents: seg.priceCents,
                    departureAt: seg.departureAt,
                    status: SegmentStatus.PENDING,
                    completedAt: 0
                })
            );
        }

        itineraries[itineraryId] = Itinerary({
            id: itineraryId,
            passenger: msg.sender,
            totalAmount: totalAmount,
            earliestDeparture: earliestDeparture,
            completedSegments: 0,
            segmentCount: segments.length,
            status: ItineraryStatus.ACTIVE,
            createdAt: block.timestamp
        });

        require(token.transferFrom(msg.sender, address(this), totalAmount), "Escrow transfer failed");
        emit ItineraryCreated(itineraryId, msg.sender, totalAmount, segments.length);
    }

    function completeSegment(bytes32 itineraryId, uint256 segmentIndex) external {
        Itinerary storage it = itineraries[itineraryId];
        require(it.status == ItineraryStatus.ACTIVE, "Itinerary not active");
        require(segmentIndex < it.segmentCount, "Invalid segment index");

        SegmentState storage seg = itinerarySegments[itineraryId][segmentIndex];
        require(msg.sender == seg.driver, "Only segment driver");
        require(seg.status == SegmentStatus.PENDING, "Segment already finalized");

        seg.status = SegmentStatus.COMPLETED;
        seg.completedAt = block.timestamp;
        it.completedSegments += 1;

        emit SegmentCompleted(itineraryId, segmentIndex, seg.driver, block.timestamp);

        if (it.completedSegments == it.segmentCount) {
            it.status = ItineraryStatus.SETTLED;
            _settleItinerary(itineraryId, it);
        }
    }

    function cancelByPassenger(bytes32 itineraryId) external {
        Itinerary storage it = itineraries[itineraryId];
        require(it.status == ItineraryStatus.ACTIVE, "Itinerary not active");
        require(msg.sender == it.passenger, "Only passenger");
        require(it.completedSegments == 0, "Segment already completed");

        it.status = ItineraryStatus.CANCELLED_BY_PASSENGER;

        uint256 timeLeft = it.earliestDeparture > block.timestamp
            ? it.earliestDeparture - block.timestamp
            : 0;

        uint256 refund = 0;
        uint256 retained = 0;

        if (timeLeft >= 24 hours) {
            refund = it.totalAmount;
            require(token.transfer(it.passenger, refund), "Refund failed");
        } else if (timeLeft >= 2 hours) {
            SegmentState[] storage segs = itinerarySegments[itineraryId];
            for (uint256 i = 0; i < segs.length; i++) {
                uint256 fee = (segs[i].priceCents * 30) / 100;
                if (fee > 0) {
                    retained += fee;
                    require(token.transfer(segs[i].driver, fee), "Driver fee failed");
                }
            }
            refund = it.totalAmount - retained;
            if (refund > 0) {
                require(token.transfer(it.passenger, refund), "Refund failed");
            }
        } else {
            SegmentState[] storage segs = itinerarySegments[itineraryId];
            for (uint256 i = 0; i < segs.length; i++) {
                retained += segs[i].priceCents;
                require(token.transfer(segs[i].driver, segs[i].priceCents), "Driver fee failed");
            }
            reputation.recordSystemEvent(
                itineraryId,
                0,
                it.passenger,
                it.passenger,
                REP_LATE_CANCELLATION,
                "Cancelamento tardio efetuado com menos de 2 horas da partida."
            );
        }

        emit ItineraryCancelledByPassenger(itineraryId, it.passenger, refund, retained);
    }

    function cancelByDriver(bytes32 itineraryId, uint256 segmentIndex) external {
        Itinerary storage it = itineraries[itineraryId];
        require(it.status == ItineraryStatus.ACTIVE, "Itinerary not active");
        require(it.completedSegments == 0, "Segment already completed");
        require(segmentIndex < it.segmentCount, "Invalid segment index");

        SegmentState storage seg = itinerarySegments[itineraryId][segmentIndex];
        require(msg.sender == seg.driver, "Only segment driver");

        it.status = ItineraryStatus.CANCELLED_BY_DRIVER;
        require(token.transfer(it.passenger, it.totalAmount), "Refund failed");

        reputation.recordSystemEvent(
            itineraryId,
            segmentIndex,
            seg.driver,
            seg.driver,
            REP_DRIVER_CANCELLATION,
            "Motorista cancelou carona que ja possuia passageiro confirmado."
        );

        emit ItineraryCancelledByDriver(itineraryId, segmentIndex, seg.driver, it.totalAmount);
    }

    function reportNoShow(
        bytes32 itineraryId,
        uint256 segmentIndex,
        string calldata reason
    ) external {
        Itinerary storage it = itineraries[itineraryId];
        require(it.status == ItineraryStatus.ACTIVE, "Itinerary not active");
        require(segmentIndex < it.segmentCount, "Invalid segment index");

        SegmentState storage seg = itinerarySegments[itineraryId][segmentIndex];
        require(msg.sender == seg.driver, "Only segment driver");
        require(seg.status == SegmentStatus.PENDING, "Segment already finalized");

        seg.status = SegmentStatus.NO_SHOW;
        it.status = ItineraryStatus.NO_SHOW;

        uint256 totalPaid = 0;
        SegmentState[] storage segs = itinerarySegments[itineraryId];
        for (uint256 i = 0; i < segs.length; i++) {
            if (segs[i].status == SegmentStatus.COMPLETED || i == segmentIndex) {
                totalPaid += segs[i].priceCents;
                require(token.transfer(segs[i].driver, segs[i].priceCents), "Driver payout failed");
            }
        }

        uint256 refund = it.totalAmount - totalPaid;
        if (refund > 0) {
            require(token.transfer(it.passenger, refund), "Refund failed");
        }

        string memory comment = bytes(reason).length > 0
            ? reason
            : "Passageiro nao compareceu ao local de embarque (No-show).";
        reputation.recordSystemEvent(
            itineraryId,
            segmentIndex,
            seg.driver,
            it.passenger,
            REP_NO_SHOW,
            comment
        );

        emit NoShowReported(itineraryId, segmentIndex, seg.driver, it.passenger, totalPaid, refund);
    }

    function getItinerary(bytes32 itineraryId) external view returns (Itinerary memory) {
        return itineraries[itineraryId];
    }

    function getSegment(bytes32 itineraryId, uint256 segmentIndex)
        external
        view
        returns (SegmentState memory)
    {
        require(segmentIndex < itineraries[itineraryId].segmentCount, "Invalid segment index");
        return itinerarySegments[itineraryId][segmentIndex];
    }

    function getSegments(bytes32 itineraryId) external view returns (SegmentState[] memory) {
        return itinerarySegments[itineraryId];
    }

    function getSegmentParticipation(bytes32 itineraryId, uint256 segmentIndex)
        external
        view
        returns (
            address passenger,
            address driver,
            uint8 itineraryStatus,
            uint8 segmentStatus
        )
    {
        Itinerary storage it = itineraries[itineraryId];
        if (it.status == ItineraryStatus.NONE || segmentIndex >= it.segmentCount) {
            return (address(0), address(0), 0, 0);
        }
        SegmentState storage seg = itinerarySegments[itineraryId][segmentIndex];
        return (it.passenger, seg.driver, uint8(it.status), uint8(seg.status));
    }

    function _settleItinerary(bytes32 itineraryId, Itinerary storage it) internal {
        SegmentState[] storage segs = itinerarySegments[itineraryId];
        for (uint256 i = 0; i < segs.length; i++) {
            require(token.transfer(segs[i].driver, segs[i].priceCents), "Settlement transfer failed");
        }
        emit ItinerarySettled(itineraryId, it.totalAmount);
    }
}
